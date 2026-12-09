import { DurableObject } from "cloudflare:workers";

export interface Env {
  RELAY_ROOM: DurableObjectNamespace<RelayRoom>;
  /**
   * Optional shared secret to restrict which desktop bridges may connect to this relay.
   * Leave unset for zero-config personal deployment.
   */
  RELAY_SECRET?: string;
}

interface DesktopAttachment {
  tokenHash: string;
  connectedAt: number;
}

interface RelayRequestHeader {
  id: string;
  method: string;
  path: string;
  headers: Record<string, string>;
}

interface RelayResponseHeader {
  id: string;
  status: number;
  headers: Record<string, string>;
}

interface PendingRequest {
  resolve: (response: Response) => void;
  reject: (reason: Error) => void;
  timer: ReturnType<typeof setTimeout>;
}

const MAX_BODY_BYTES = 22 * 1024 * 1024; // 22 MiB (covers 20 MiB attachments + multipart overhead)
const CONNECTION_ID_RE = /^[a-zA-Z0-9._-]{8,128}$/;
const TOKEN_HASH_PREFIX = "yeet-relay-v1:";
const textEncoder = new TextEncoder();
const textDecoder = new TextDecoder();

function jsonResponse(body: Record<string, unknown>, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "Content-Type": "application/json; charset=utf-8",
      "Cache-Control": "no-store",
    },
  });
}

function timingSafeEqual(a: string, b: string): boolean {
  const aBytes = textEncoder.encode(a);
  const bBytes = textEncoder.encode(b);
  if (aBytes.length !== bBytes.length) {
    return false;
  }
  let diff = 0;
  for (let i = 0; i < aBytes.length; i++) {
    diff |= aBytes[i] ^ bBytes[i];
  }
  return diff === 0;
}

async function sha256Hex(input: string): Promise<string> {
  const digest = await crypto.subtle.digest("SHA-256", textEncoder.encode(input));
  const bytes = new Uint8Array(digest);
  let hex = "";
  for (let i = 0; i < bytes.length; i++) {
    hex += bytes[i].toString(16).padStart(2, "0");
  }
  return hex;
}

function encodeFrame(header: object, body: Uint8Array): ArrayBuffer {
  const headerBytes = textEncoder.encode(JSON.stringify(header));
  const out = new Uint8Array(4 + headerBytes.length + body.length);
  const view = new DataView(out.buffer);
  view.setUint32(0, headerBytes.length, false);
  out.set(headerBytes, 4);
  if (body.length > 0) {
    out.set(body, 4 + headerBytes.length);
  }
  return out.buffer;
}

function decodeFrame<T>(raw: ArrayBuffer): { header: T; body: Uint8Array } | null {
  if (raw.byteLength < 4) {
    return null;
  }
  const view = new DataView(raw);
  const headerLen = view.getUint32(0, false);
  if (headerLen === 0 || 4 + headerLen > raw.byteLength) {
    return null;
  }
  const headerBytes = new Uint8Array(raw, 4, headerLen);
  const body = new Uint8Array(raw, 4 + headerLen);
  try {
    const header = JSON.parse(textDecoder.decode(headerBytes)) as T;
    return { header, body };
  } catch {
    return null;
  }
}

function extractBearerToken(request: Request): string {
  const auth = request.headers.get("Authorization") ?? "";
  if (!auth.startsWith("Bearer ")) {
    return "";
  }
  return auth.slice("Bearer ".length).trim();
}

export class RelayRoom extends DurableObject<Env> {
  private pending = new Map<string, PendingRequest>();

  constructor(ctx: DurableObjectState, env: Env) {
    super(ctx, env);
    // Edge handles "ping" -> "pong" without waking the Durable Object from hibernation.
    this.ctx.setWebSocketAutoResponse(new WebSocketRequestResponsePair("ping", "pong"));
  }

  async fetch(request: Request): Promise<Response> {
    const url = new URL(request.url);
    const mode = request.headers.get("X-Yeet-Relay-Mode");

    if (mode === "tunnel") {
      return this.handleDesktopTunnel(request);
    }
    if (mode === "status") {
      return this.handleStatus();
    }
    if (mode === "bridge") {
      return this.handleBridgeRequest(request, url);
    }

    return jsonResponse({ ok: false, error: "Invalid relay route" }, 404);
  }

  private handleDesktopTunnel(request: Request): Response {
    if (request.headers.get("Upgrade")?.toLowerCase() !== "websocket") {
      return jsonResponse({ ok: false, error: "Expected WebSocket upgrade" }, 426);
    }

    const tokenHash = extractBearerToken(request).toLowerCase();
    if (!/^[0-9a-f]{64}$/.test(tokenHash)) {
      return jsonResponse({ ok: false, error: "Invalid relay token hash" }, 401);
    }

    // Close any previous desktop connection for this connectionID.
    for (const existing of this.ctx.getWebSockets("desktop")) {
      try {
        existing.close(4000, "Replaced by newer desktop connection");
      } catch {
        // Ignore already-closed sockets.
      }
    }
    this.rejectAllPending(new Error("Desktop connection replaced"));

    const pair = new WebSocketPair();
    const [client, server] = Object.values(pair);

    this.ctx.acceptWebSocket(server, ["desktop"]);
    const attachment: DesktopAttachment = {
      tokenHash,
      connectedAt: Date.now(),
    };
    server.serializeAttachment(attachment);

    return new Response(null, { status: 101, webSocket: client });
  }

  private handleStatus(): Response {
    const sockets = this.ctx.getWebSockets("desktop");
    if (sockets.length === 0) {
      return jsonResponse({ ok: true, online: false });
    }
    const att = sockets[0].deserializeAttachment() as DesktopAttachment | null;
    return jsonResponse({
      ok: true,
      online: true,
      connectedAt: att?.connectedAt ?? null,
    });
  }

  private async handleBridgeRequest(request: Request, url: URL): Promise<Response> {
    const sockets = this.ctx.getWebSockets("desktop");
    if (sockets.length === 0) {
      return jsonResponse({ ok: false, error: "Desktop bridge is offline" }, 503);
    }
    const desktopWS = sockets[0];
    const attachment = desktopWS.deserializeAttachment() as DesktopAttachment | null;
    if (!attachment?.tokenHash) {
      return jsonResponse({ ok: false, error: "Desktop bridge session invalid" }, 503);
    }

    const forwardPath = request.headers.get("X-BD-Forward-Path") ?? "/healthz";
    const isPublicHealthz = request.method === "GET" && (forwardPath === "/healthz" || forwardPath.startsWith("/healthz?"));

    if (!isPublicHealthz) {
      const bearer = extractBearerToken(request);
      if (!bearer) {
        return jsonResponse({ ok: false, error: "Missing Bearer token" }, 401);
      }
      const providedHash = await sha256Hex(TOKEN_HASH_PREFIX + bearer);
      if (!timingSafeEqual(providedHash, attachment.tokenHash)) {
        return jsonResponse({ ok: false, error: "Invalid Bearer token" }, 403);
      }
    }

    const contentLengthHeader = request.headers.get("Content-Length");
    if (contentLengthHeader) {
      const declaredLen = Number(contentLengthHeader);
      if (Number.isFinite(declaredLen) && declaredLen > MAX_BODY_BYTES) {
        return jsonResponse({ ok: false, error: "Payload exceeds 22 MiB relay limit" }, 413);
      }
    }

    const bodyBuffer =
      request.method === "GET" || request.method === "HEAD"
        ? new Uint8Array(0)
        : new Uint8Array(await request.arrayBuffer());

    if (bodyBuffer.byteLength > MAX_BODY_BYTES) {
      return jsonResponse({ ok: false, error: "Payload exceeds 22 MiB relay limit" }, 413);
    }

    const forwardedHeaders: Record<string, string> = {};
    for (const key of ["authorization", "content-type", "accept", "user-agent"]) {
      const val = request.headers.get(key);
      if (val) {
        forwardedHeaders[key] = val;
      }
    }

    const reqId = crypto.randomUUID();
    const reqHeader: RelayRequestHeader = {
      id: reqId,
      method: request.method,
      path: forwardPath + url.search,
      headers: forwardedHeaders,
    };

    const timeoutMs = forwardPath.startsWith("/v1/attachments") ? 45_000 : 25_000;

    return await new Promise<Response>((resolve) => {
      const timer = setTimeout(() => {
        this.pending.delete(reqId);
        resolve(jsonResponse({ ok: false, error: "Desktop bridge timed out" }, 504));
      }, timeoutMs);

      this.pending.set(reqId, {
        resolve,
        reject: (err: Error) => {
          resolve(jsonResponse({ ok: false, error: err.message }, 503));
        },
        timer,
      });

      try {
        desktopWS.send(encodeFrame(reqHeader, bodyBuffer));
      } catch {
        clearTimeout(timer);
        this.pending.delete(reqId);
        resolve(jsonResponse({ ok: false, error: "Failed to reach desktop bridge" }, 503));
      }
    });
  }

  webSocketMessage(_ws: WebSocket, message: string | ArrayBuffer): void {
    if (typeof message === "string") {
      return;
    }
    const decoded = decodeFrame<RelayResponseHeader>(message);
    if (!decoded || !decoded.header.id) {
      return;
    }
    const entry = this.pending.get(decoded.header.id);
    if (!entry) {
      return;
    }
    clearTimeout(entry.timer);
    this.pending.delete(decoded.header.id);

    const headers = new Headers();
    for (const [k, v] of Object.entries(decoded.header.headers ?? {})) {
      const lower = k.toLowerCase();
      if (lower === "content-length" || lower === "transfer-encoding" || lower === "connection") {
        continue;
      }
      headers.set(k, v);
    }
    if (!headers.has("Content-Type")) {
      headers.set("Content-Type", "application/json; charset=utf-8");
    }

    entry.resolve(
      new Response(decoded.body, {
        status: decoded.header.status || 200,
        headers,
      })
    );
  }

  webSocketClose(ws: WebSocket): void {
    try {
      ws.close();
    } catch {
      // Ignore.
    }
    this.rejectAllPending(new Error("Desktop bridge disconnected"));
  }

  webSocketError(ws: WebSocket): void {
    try {
      ws.close(1011, "WebSocket error");
    } catch {
      // Ignore.
    }
    this.rejectAllPending(new Error("Desktop bridge connection error"));
  }

  private rejectAllPending(err: Error): void {
    for (const [id, entry] of this.pending.entries()) {
      clearTimeout(entry.timer);
      entry.reject(err);
      this.pending.delete(id);
    }
  }
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    const pathname = url.pathname;

    if (pathname === "/" || pathname === "") {
      return jsonResponse({
        ok: true,
        service: "yeet-relay",
        version: "1.0.0",
        hint: "Paste this URL into Yeet Bridge (/pair) as your Cloudflare Relay URL.",
      });
    }

    if (pathname === "/healthz") {
      return jsonResponse({ ok: true, service: "yeet-relay", version: "1.0.0" });
    }

    // Desktop outbound WebSocket tunnel: GET /tunnel/<connectionID>
    if (pathname.startsWith("/tunnel/")) {
      const connectionID = pathname.slice("/tunnel/".length).replace(/\/+$/, "");
      if (!CONNECTION_ID_RE.test(connectionID)) {
        return jsonResponse({ ok: false, error: "Invalid connectionID" }, 400);
      }

      if (env.RELAY_SECRET && env.RELAY_SECRET.trim() !== "") {
        const providedSecret =
          request.headers.get("X-Relay-Secret") ?? url.searchParams.get("secret") ?? "";
        if (!timingSafeEqual(providedSecret, env.RELAY_SECRET.trim())) {
          return jsonResponse({ ok: false, error: "Invalid relay secret" }, 403);
        }
      }

      const stub = env.RELAY_ROOM.getByName(connectionID);
      const headers = new Headers(request.headers);
      headers.set("X-Yeet-Relay-Mode", "tunnel");
      return stub.fetch(new Request(request.url, { method: request.method, headers }));
    }

    // Optional online status probe: GET /status/<connectionID>
    if (pathname.startsWith("/status/") && request.method === "GET") {
      const connectionID = pathname.slice("/status/".length).replace(/\/+$/, "");
      if (!CONNECTION_ID_RE.test(connectionID)) {
        return jsonResponse({ ok: false, error: "Invalid connectionID" }, 400);
      }
      const stub = env.RELAY_ROOM.getByName(connectionID);
      return stub.fetch(new Request(request.url, { headers: { "X-Yeet-Relay-Mode": "status" } }));
    }

    // Mobile HTTP client endpoint: ANY /bridge/<connectionID>/<rest...>
    if (pathname.startsWith("/bridge/")) {
      const rest = pathname.slice("/bridge/".length);
      const slashIdx = rest.indexOf("/");
      const connectionID = slashIdx === -1 ? rest : rest.slice(0, slashIdx);
      const forwardPath = slashIdx === -1 ? "/healthz" : rest.slice(slashIdx) || "/healthz";

      if (!CONNECTION_ID_RE.test(connectionID)) {
        return jsonResponse({ ok: false, error: "Invalid connectionID" }, 400);
      }

      const stub = env.RELAY_ROOM.getByName(connectionID);
      const headers = new Headers(request.headers);
      headers.set("X-Yeet-Relay-Mode", "bridge");
      headers.set("X-BD-Forward-Path", forwardPath);

      return stub.fetch(
        new Request(request.url, {
          method: request.method,
          headers,
          body: request.method === "GET" || request.method === "HEAD" ? undefined : request.body,
        })
      );
    }

    return jsonResponse({ ok: false, error: "Not found" }, 404);
  },
};

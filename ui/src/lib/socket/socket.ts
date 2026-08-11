"use client";

import { API_URL } from "@/lib/api/client";

const BINARY_PREFIX = 0x01;

type Listener = (...args: any[]) => void;
type AckFn = (payload: any) => void;

function encodeBinary(event: string, payload: Uint8Array): ArrayBuffer {
  const name = new TextEncoder().encode(event);
  const out = new Uint8Array(3 + name.length + payload.length);
  out[0] = BINARY_PREFIX;
  out[1] = (name.length >> 8) & 0xff;
  out[2] = name.length & 0xff;
  out.set(name, 3);
  out.set(payload, 3 + name.length);
  return out.buffer;
}

function decodeBinary(
  buffer: ArrayBuffer,
): { event: string; payload: Uint8Array } | null {
  const view = new Uint8Array(buffer);
  if (view.length < 3 || view[0] !== BINARY_PREFIX) return null;
  const nameLength = (view[1] << 8) | view[2];
  if (view.length < 3 + nameLength) return null;
  return {
    event: new TextDecoder().decode(view.subarray(3, 3 + nameLength)),
    payload: view.subarray(3 + nameLength),
  };
}

export class RealtimeClient {
  readonly url: string;
  private token: string;
  private ws: WebSocket | null = null;
  private listeners = new Map<string, Set<Listener>>();
  private acks = new Map<string, AckFn>();
  private queue: Array<string | ArrayBuffer> = [];
  private rooms = { workspaces: new Set<string>(), files: new Set<string>() };
  private attempts = 0;
  private ackCounter = 0;
  private closedByUser = false;

  id: string | null = null;
  connected = false;

  constructor(url: string, token: string) {
    this.url = url;
    this.token = token;
    this.open();
  }

  private open() {
    const target = `${this.url}?token=${encodeURIComponent(this.token)}`;
    const ws = new WebSocket(target);
    ws.binaryType = "arraybuffer";
    this.ws = ws;

    ws.onopen = () => {
      this.connected = true;
      this.attempts = 0;
      for (const workspaceId of this.rooms.workspaces) {
        this.emit("workspace:join", { workspaceId });
      }
      for (const fileId of this.rooms.files) {
        this.emit("file:join", { fileId });
      }
      while (this.queue.length > 0) {
        const frame = this.queue.shift();
        if (frame) ws.send(frame as any);
      }
      this.dispatch("connect", undefined);
    };

    ws.onmessage = (event) => {
      if (event.data instanceof ArrayBuffer) {
        const decoded = decodeBinary(event.data);
        if (decoded) this.dispatch(decoded.event, decoded.payload);
        return;
      }
      try {
        const frame = JSON.parse(event.data);
        if (frame.ackId && this.acks.has(frame.ackId)) {
          this.acks.get(frame.ackId)?.(frame.data);
          this.acks.delete(frame.ackId);
          return;
        }
        if (frame.event === "connected" && frame.data?.socketId) {
          this.id = frame.data.socketId;
        }
        this.dispatch(frame.event, frame.data);
      } catch {
        // ignore malformed frames
      }
    };

    ws.onclose = () => {
      this.connected = false;
      this.dispatch("disconnect", "transport close");
      if (!this.closedByUser) this.scheduleReconnect();
    };

    ws.onerror = (err) => this.dispatch("connect_error", err);
  }

  private scheduleReconnect() {
    this.attempts += 1;
    const delay = Math.min(1000 * 2 ** (this.attempts - 1), 15000);
    setTimeout(() => {
      if (!this.closedByUser) this.open();
    }, delay);
  }

  private dispatch(event: string, data: any) {
    const handlers = this.listeners.get(event);
    if (!handlers) return;
    for (const handler of [...handlers]) handler(data);
  }

  private send(frame: string | ArrayBuffer) {
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(frame as any);
    } else {
      this.queue.push(frame);
    }
  }

  emit(event: string, data?: any, ack?: AckFn) {
    if (event === "workspace:join" && data?.workspaceId) {
      this.rooms.workspaces.add(data.workspaceId);
    }
    if (event === "workspace:leave" && data?.workspaceId) {
      this.rooms.workspaces.delete(data.workspaceId);
    }
    if (event === "file:join" && data?.fileId) {
      this.rooms.files.add(data.fileId);
    }
    if (event === "file:leave" && data?.fileId) {
      this.rooms.files.delete(data.fileId);
    }

    if (data?.update instanceof Uint8Array) {
      this.send(encodeBinary(event, data.update));
      return this;
    }
    if (data instanceof Uint8Array) {
      this.send(encodeBinary(event, data));
      return this;
    }

    const frame: Record<string, unknown> = { event, data };
    if (ack) {
      const ackId = `a${++this.ackCounter}`;
      this.acks.set(ackId, ack);
      frame.ackId = ackId;
    }
    this.send(JSON.stringify(frame));
    return this;
  }

  on(event: string, handler: Listener) {
    if (!this.listeners.has(event)) this.listeners.set(event, new Set());
    this.listeners.get(event)?.add(handler);
    return this;
  }

  once(event: string, handler: Listener) {
    const wrapped: Listener = (payload) => {
      this.off(event, wrapped);
      handler(payload);
    };
    return this.on(event, wrapped);
  }

  off(event: string, handler?: Listener) {
    if (!handler) {
      this.listeners.delete(event);
      return this;
    }
    this.listeners.get(event)?.delete(handler);
    return this;
  }

  get volatile() {
    return this;
  }

  set auth(value: Record<string, any>) {
    if (value?.token) this.token = value.token;
  }

  get auth(): Record<string, any> {
    return { token: this.token };
  }

  connect() {
    if (!this.connected) {
      this.closedByUser = false;
      this.open();
    }
    return this;
  }

  setToken(token: string) {
    this.token = token;
  }

  disconnect() {
    this.closedByUser = true;
    this.ws?.close();
    this.ws = null;
    this.connected = false;
  }
}

let socket: RealtimeClient | null = null;
let currentUserId: string | null | undefined = null;

function realtimeURL() {
  const base = process.env.NEXT_PUBLIC_REALTIME_URL ?? API_URL;
  return base.replace(/^http/, "ws").replace(/\/$/, "") + "/ws";
}

export function getSocket(token?: string, userId?: string) {
  if (typeof window === "undefined") return null;
  if (!socket && (!token || !userId)) return null;

  if (!socket) {
    if (!token || !userId) return null;
    socket = new RealtimeClient(realtimeURL(), token);
    currentUserId = userId;
    return socket;
  }

  if (userId && currentUserId !== userId && token) {
    currentUserId = userId;
    socket.setToken(token);
  }
  return socket;
}

export function disconnectSocket() {
  socket?.disconnect();
  socket = null;
  currentUserId = null;
}

export type Socket = RealtimeClient;

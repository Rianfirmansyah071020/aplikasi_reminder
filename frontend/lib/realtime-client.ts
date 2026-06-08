import { safeFetch } from "@/lib/api";
import type { RealtimeMessage } from "@/types/delivery";

export type RealtimeState =
  | "connecting"
  | "connected"
  | "disconnected"
  | "error"
  | "disabled";

type MessageListener = {
  id: number;
  events: Set<string>;
  callback: (message: RealtimeMessage) => void;
};

type StatusListener = (status: RealtimeState) => void;

type RealtimeStatusPayload = {
  data?: {
    enabled?: boolean;
    reconnect_min_ms?: number;
    reconnect_max_ms?: number;
  };
};

const DEFAULT_ENDPOINT = "/api/realtime/stream";
const MIN_RECONNECT_MS = 2_000;
const MAX_RECONNECT_MS = 60_000;

function apiBaseWithoutTrailingApi() {
  const raw = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8000/api";
  return raw.replace(/\/+$/, "").replace(/\/api$/i, "");
}

const REALTIME_URL =
  process.env.NEXT_PUBLIC_REALTIME_URL ||
  `${apiBaseWithoutTrailingApi()}/api/realtime/stream`;

function buildRealtimeUrl(endpoint: string) {
  if (/^https?:\/\//i.test(endpoint)) return endpoint;
  const cleanEndpoint = endpoint.startsWith("/") ? endpoint : `/${endpoint}`;
  if (
    cleanEndpoint === "/api/realtime/stream" &&
    /^https?:\/\//i.test(REALTIME_URL)
  ) {
    return REALTIME_URL.replace(/\/+$/, "");
  }
  return `${apiBaseWithoutTrailingApi()}${cleanEndpoint}`;
}

function normalizeEventName(eventName: string) {
  return eventName.trim() || "realtime";
}

function asPositiveNumber(value: unknown, fallback: number) {
  const parsed = Number(value);
  return Number.isFinite(parsed) && parsed > 0 ? parsed : fallback;
}

class BrowserRealtimeClient {
  private source: EventSource | null = null;
  private status: RealtimeState = "disconnected";
  private listeners = new Map<number, MessageListener>();
  private statusListeners = new Set<StatusListener>();
  private boundEventHandlers = new Map<string, (event: Event) => void>();
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private retryAttempt = 0;
  private nextListenerId = 1;
  private endpoint = DEFAULT_ENDPOINT;
  private connecting = false;
  private reconnectMinMs = MIN_RECONNECT_MS;
  private reconnectMaxMs = MAX_RECONNECT_MS;

  constructor() {
    if (typeof window !== "undefined") {
      window.addEventListener("online", () => {
        if (this.hasListeners() && this.status !== "connected") {
          this.scheduleReconnect(0);
        }
      });
      window.addEventListener("offline", () => {
        this.setStatus("disconnected");
        this.closeSource();
      });
    }
  }

  getStatus() {
    return this.status;
  }

  subscribe(options: {
    endpoint?: string;
    events?: string[];
    onMessage: (message: RealtimeMessage) => void;
    onStatus?: StatusListener;
  }) {
    const id = this.nextListenerId++;
    const events = new Set((options.events || ["realtime"]).map(normalizeEventName));
    this.endpoint = options.endpoint || DEFAULT_ENDPOINT;
    this.listeners.set(id, { id, events, callback: options.onMessage });

    if (options.onStatus) {
      this.statusListeners.add(options.onStatus);
      options.onStatus(this.status);
    }

    this.ensureEventHandlers();
    void this.connect();

    return () => {
      this.listeners.delete(id);
      if (options.onStatus) this.statusListeners.delete(options.onStatus);
      if (!this.hasListeners()) {
        this.clearReconnectTimer();
        this.closeSource();
        this.setStatus("disconnected");
      }
    };
  }

  private hasListeners() {
    return this.listeners.size > 0;
  }

  private setStatus(nextStatus: RealtimeState) {
    if (this.status === nextStatus) return;
    this.status = nextStatus;
    this.statusListeners.forEach((listener) => listener(nextStatus));
  }

  private activeEvents() {
    const events = new Set<string>();
    this.listeners.forEach((listener) => {
      listener.events.forEach((eventName) => events.add(eventName));
    });
    events.add("realtime");
    return events;
  }

  private ensureEventHandlers() {
    if (!this.source) return;
    this.activeEvents().forEach((eventName) => {
      if (eventName === "connected") return;
      if (this.boundEventHandlers.has(eventName)) return;
      const handler = (event: Event) => this.dispatchEvent(eventName, event);
      this.boundEventHandlers.set(eventName, handler);
      this.source?.addEventListener(eventName, handler);
    });
  }

  private removeEventHandlers() {
    if (!this.source) {
      this.boundEventHandlers.clear();
      return;
    }
    this.boundEventHandlers.forEach((handler, eventName) => {
      this.source?.removeEventListener(eventName, handler);
    });
    this.boundEventHandlers.clear();
  }

  private dispatchEvent(eventName: string, event: Event) {
    try {
      const message = JSON.parse((event as MessageEvent).data) as RealtimeMessage;
      this.listeners.forEach((listener) => {
        if (listener.events.has(eventName)) listener.callback(message);
      });
    } catch (error) {
      console.error("Realtime parse error", error);
    }
  }

  private clearReconnectTimer() {
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }

  private closeSource() {
    if (!this.source) return;
    this.removeEventHandlers();
    this.source.close();
    this.source = null;
    this.connecting = false;
  }

  private scheduleReconnect(delayOverride?: number) {
    if (!this.hasListeners() || typeof window === "undefined") return;
    this.clearReconnectTimer();
    const exponentialDelay = Math.min(
      this.reconnectMaxMs,
      this.reconnectMinMs * Math.max(1, 2 ** Math.min(this.retryAttempt, 5)),
    );
    const delay = typeof delayOverride === "number" ? delayOverride : exponentialDelay;
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      void this.connect();
    }, delay);
  }

  private async preflight() {
    const payload = await safeFetch<RealtimeStatusPayload>("/api/realtime/status");
    const data = payload?.data ?? {};
    this.reconnectMinMs = asPositiveNumber(data.reconnect_min_ms, MIN_RECONNECT_MS);
    this.reconnectMaxMs = asPositiveNumber(data.reconnect_max_ms, MAX_RECONNECT_MS);
    return data.enabled !== false;
  }

  private async connect() {
    if (typeof window === "undefined" || !this.hasListeners()) return;
    if (this.connecting || (this.source && this.source.readyState !== EventSource.CLOSED)) return;
    if (typeof navigator !== "undefined" && navigator.onLine === false) {
      this.setStatus("disconnected");
      return;
    }

    this.connecting = true;
    this.setStatus("connecting");

    try {
      const enabled = await this.preflight();
      if (!enabled) {
        this.connecting = false;
        this.setStatus("disabled");
        return;
      }
    } catch (error) {
      this.connecting = false;
      this.closeSource();
      this.setStatus("error");
      const status = Number((error as { status?: number })?.status || 0);
      if (status === 401 || status === 403) {
        return;
      }
      this.retryAttempt += 1;
      this.scheduleReconnect();
      return;
    }

    try {
      this.closeSource();
      this.connecting = true;
      this.source = new EventSource(buildRealtimeUrl(this.endpoint), {
        withCredentials: true,
      });
      this.source.onopen = () => {
        this.retryAttempt = 0;
        this.connecting = false;
        this.setStatus("connected");
      };
      this.source.addEventListener("connected", () => {
        this.retryAttempt = 0;
        this.connecting = false;
        this.setStatus("connected");
      });
      this.source.onerror = () => {
        this.connecting = false;
        this.closeSource();
        this.setStatus("error");
        this.retryAttempt += 1;
        this.scheduleReconnect();
      };
      this.ensureEventHandlers();
    } catch (error) {
      console.error("Realtime connection error", error);
      this.connecting = false;
      this.closeSource();
      this.setStatus("error");
      this.retryAttempt += 1;
      this.scheduleReconnect();
    }
  }
}

export const realtimeClient = new BrowserRealtimeClient();

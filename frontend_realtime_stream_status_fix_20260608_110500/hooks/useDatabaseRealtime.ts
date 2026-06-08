"use client";

import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { safeFetch } from "@/lib/api";
import { useRealtime } from "@/hooks/useRealtime";
import type { RealtimeMessage } from "@/types/delivery";

type Options = {
  modules?: string[];
  debounceMs?: number;
  enabled?: boolean;
  fallbackPollingMs?: number;
};

type RuntimeRealtimeMode = "instant" | "debounce";

type RuntimeRealtimeConfig = {
  enabled: boolean;
  mode: RuntimeRealtimeMode;
  debounceMs: number;
  fallbackPollingMs: number;
  coalesceWhileFetching: boolean;
};

const DEFAULT_REALTIME_CONFIG: RuntimeRealtimeConfig = {
  enabled: true,
  mode: "instant",
  debounceMs: 0,
  fallbackPollingMs: 60000,
  coalesceWhileFetching: true,
};

const REALTIME_CONFIG_STORAGE_KEY = "app:runtime:realtime-config";
export const REALTIME_CONFIG_UPDATED_EVENT = "settings:realtime-config-updated";

let realtimeConfigCache: RuntimeRealtimeConfig | null = null;
let realtimeConfigPromise: Promise<RuntimeRealtimeConfig> | null = null;

const moduleAliases: Record<string, string[]> = {
  access: ["access", "role", "roles", "permission", "permissions", "akun", "account", "accounts"],
  contacts: ["contacts", "contact"],
  contact: ["contacts", "contact"],
  reminder: ["reminder", "reminders"],
  reminders: ["reminder", "reminders"],
  template_message: [
    "template_message",
    "template-message",
    "template-messages",
    "template_messages",
    "template",
  ],
  template: [
    "template_message",
    "template-message",
    "template-messages",
    "template_messages",
    "template",
  ],
  jenis_aplikasi: ["jenis_aplikasi", "jenis-aplikasi"],
  jenis_template: ["jenis_template", "jenis-template"],
  delivery_log: [
    "delivery_log",
    "delivery_logs",
    "delivery-logs",
    "delivery",
    "notification_delivery_logs",
  ],
  delivery_logs: [
    "delivery_log",
    "delivery_logs",
    "delivery-logs",
    "delivery",
    "notification_delivery_logs",
  ],
  audit_log: ["audit_log", "audit_logs", "audit-logs"],
  audit_logs: ["audit_log", "audit_logs", "audit-logs"],
  subscription: ["subscription", "subscriptions"],
  payment: ["payment", "payments"],
  settings: ["settings", "setting"],
  role: ["role", "roles", "access"],
  roles: ["role", "roles", "access"],
  permission: ["permission", "permissions", "access"],
  permissions: ["permission", "permissions", "access"],
  akun: ["akun", "account", "accounts"],
  instansi: ["instansi", "institusi", "tenant"],
  petugas: ["petugas", "staff", "user"],
  system_status: ["system_status", "system", "status"],
};

function normalize(value: string) {
  return value.trim().toLowerCase().replace(/-/g, "_");
}

function eventMatches(message: RealtimeMessage, modules: string[]) {
  if (modules.length === 0) return true;
  const event = normalize(String(message?.event || ""));
  const moduleName = normalize(
    String(message?.module || event.split(".")[0] || ""),
  );
  return modules.some((rawModule) => {
    const aliases = moduleAliases[normalize(rawModule)] ?? [rawModule];
    return aliases.some((alias) => {
      const key = normalize(alias);
      return moduleName === key || event.startsWith(`${key}.`);
    });
  });
}

function asNumber(value: unknown, fallback: number) {
  const numberValue = Number(value);
  return Number.isFinite(numberValue) ? numberValue : fallback;
}

function clamp(value: number, min: number, max: number) {
  return Math.max(min, Math.min(max, value));
}

function normalizeRealtimeConfig(raw: any): RuntimeRealtimeConfig {
  const root = raw?.data ?? raw ?? {};
  const nested = root?.Realtime ?? root?.realtime ?? {};
  const enabledRaw =
    nested?.enabled ??
    nested?.Enabled ??
    root?.enabled ??
    root?.RealtimeEnabled ??
    root?.realtime_enabled;
  const modeRaw =
    nested?.mode ??
    nested?.Mode ??
    root?.RealtimeMode ??
    root?.realtime_mode ??
    root?.mode;
  const debounceRaw =
    nested?.debounce_ms ??
    nested?.DebounceMs ??
    root?.debounceMs ??
    root?.debounce_ms ??
    root?.RealtimeDebounceMs ??
    root?.realtime_debounce_ms;
  const fallbackRaw =
    nested?.fallback_polling_ms ??
    nested?.FallbackPollingMs ??
    root?.fallbackPollingMs ??
    root?.fallback_polling_ms ??
    root?.RealtimeFallbackPollingMs ??
    root?.realtime_fallback_polling_ms;
  const coalesceRaw =
    nested?.coalesce_while_fetching ??
    nested?.CoalesceWhileFetching ??
    root?.RealtimeCoalesceWhileFetching ??
    root?.realtime_coalesce_while_fetching ??
    root?.coalesceWhileFetching ??
    root?.coalesce_while_fetching;
  const mode =
    String(modeRaw || "").toLowerCase() === "debounce" ? "debounce" : "instant";
  const debounceMs = clamp(
    asNumber(
      debounceRaw,
      mode === "instant" ? 0 : DEFAULT_REALTIME_CONFIG.debounceMs,
    ),
    0,
    10000,
  );

  return {
    enabled:
      typeof enabledRaw === "boolean"
        ? enabledRaw
        : DEFAULT_REALTIME_CONFIG.enabled,
    mode,
    debounceMs: mode === "instant" ? 0 : debounceMs,
    fallbackPollingMs: clamp(
      asNumber(fallbackRaw, DEFAULT_REALTIME_CONFIG.fallbackPollingMs),
      0,
      3600000,
    ),
    coalesceWhileFetching:
      typeof coalesceRaw === "boolean"
        ? coalesceRaw
        : DEFAULT_REALTIME_CONFIG.coalesceWhileFetching,
  };
}

function readStoredRealtimeConfig() {
  if (typeof window === "undefined") return null;
  try {
    const raw = window.localStorage.getItem(REALTIME_CONFIG_STORAGE_KEY);
    return raw ? normalizeRealtimeConfig(JSON.parse(raw)) : null;
  } catch {
    return null;
  }
}

function writeStoredRealtimeConfig(config: RuntimeRealtimeConfig) {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(
      REALTIME_CONFIG_STORAGE_KEY,
      JSON.stringify(config),
    );
  } catch {
    // localStorage may be unavailable in strict privacy mode. Realtime still uses in-memory config.
  }
}

async function loadRuntimeRealtimeConfig(force = false) {
  if (!force && realtimeConfigCache) return realtimeConfigCache;
  if (!force && realtimeConfigPromise) return realtimeConfigPromise;

  realtimeConfigPromise = safeFetch<{ data?: unknown }>("/api/settings/runtime")
    .then((payload) => {
      const config = normalizeRealtimeConfig(payload);
      realtimeConfigCache = config;
      writeStoredRealtimeConfig(config);
      return config;
    })
    .catch(() => {
      const stored = readStoredRealtimeConfig();
      return stored ?? DEFAULT_REALTIME_CONFIG;
    })
    .finally(() => {
      realtimeConfigPromise = null;
    });

  return realtimeConfigPromise;
}

function extractRealtimeConfigFromEvent(event: Event) {
  const customEvent = event as CustomEvent;
  return customEvent.detail
    ? normalizeRealtimeConfig(customEvent.detail)
    : null;
}

export function useDatabaseRealtime(
  onRefresh: () => void | Promise<void>,
  options: Options = {},
) {
  const { modules = [], enabled = true } = options;
  const normalizedModules = useMemo(() => modules.map(normalize), [modules]);
  const refreshRef = useRef(onRefresh);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const refreshingRef = useRef(false);
  const pendingRefreshRef = useRef(false);
  const [lastEvent, setLastEvent] = useState<string>("");
  const [runtimeConfig, setRuntimeConfig] = useState<RuntimeRealtimeConfig>(
    DEFAULT_REALTIME_CONFIG,
  );

  useEffect(() => {
    refreshRef.current = onRefresh;
  }, [onRefresh]);

  useEffect(() => {
    const stored = readStoredRealtimeConfig();
    if (stored) setRuntimeConfig(stored);

    let cancelled = false;
    loadRuntimeRealtimeConfig()
      .then((config) => {
        if (!cancelled) setRuntimeConfig(config);
      })
      .catch(() => undefined);

    const handleConfigUpdated = (event: Event) => {
      const config = extractRealtimeConfigFromEvent(event);
      if (!config) return;
      realtimeConfigCache = config;
      writeStoredRealtimeConfig(config);
      setRuntimeConfig(config);
    };

    const handleStorage = (event: StorageEvent) => {
      if (event.key !== REALTIME_CONFIG_STORAGE_KEY || !event.newValue) return;
      try {
        setRuntimeConfig(normalizeRealtimeConfig(JSON.parse(event.newValue)));
      } catch {
        // Ignore invalid storage payload.
      }
    };

    window.addEventListener(
      REALTIME_CONFIG_UPDATED_EVENT,
      handleConfigUpdated as EventListener,
    );
    window.addEventListener("storage", handleStorage);
    return () => {
      cancelled = true;
      window.removeEventListener(
        REALTIME_CONFIG_UPDATED_EVENT,
        handleConfigUpdated as EventListener,
      );
      window.removeEventListener("storage", handleStorage);
    };
  }, []);

  const debounceMs = options.debounceMs ?? runtimeConfig.debounceMs;
  const fallbackPollingMs =
    options.fallbackPollingMs ?? runtimeConfig.fallbackPollingMs;
  const realtimeEnabled = enabled && runtimeConfig.enabled;

  const runRefresh = useCallback(async () => {
    if (runtimeConfig.coalesceWhileFetching && refreshingRef.current) {
      pendingRefreshRef.current = true;
      return;
    }

    refreshingRef.current = true;
    try {
      await refreshRef.current?.();
    } finally {
      refreshingRef.current = false;
      if (pendingRefreshRef.current) {
        pendingRefreshRef.current = false;
        void runRefresh();
      }
    }
  }, [runtimeConfig.coalesceWhileFetching]);

  const scheduleRefresh = useCallback(() => {
    if (timerRef.current) {
      clearTimeout(timerRef.current);
      timerRef.current = null;
    }

    if (debounceMs <= 0) {
      void runRefresh();
      return;
    }

    timerRef.current = setTimeout(() => {
      timerRef.current = null;
      void runRefresh();
    }, debounceMs);
  }, [debounceMs, runRefresh]);

  const handleMessage = useCallback(
    (message: RealtimeMessage) => {
      if (!realtimeEnabled) return;
      if (!eventMatches(message, normalizedModules)) return;
      setLastEvent(String(message?.event || ""));
      scheduleRefresh();
    },
    [realtimeEnabled, normalizedModules, scheduleRefresh],
  );

  const realtime = useRealtime({
    onMessage: handleMessage,
    events: ["realtime"],
    enabled: realtimeEnabled,
  });

  useEffect(() => {
    if (
      !realtimeEnabled ||
      realtime.status === "connected" ||
      fallbackPollingMs <= 0
    )
      return;
    const timer = setInterval(() => {
      void runRefresh();
    }, fallbackPollingMs);
    return () => clearInterval(timer);
  }, [fallbackPollingMs, realtime.status, realtimeEnabled, runRefresh]);

  useEffect(() => {
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, []);

  return { ...realtime, lastEvent, realtimeConfig: runtimeConfig };
}

export const useRealtimeRefresh = useDatabaseRealtime;

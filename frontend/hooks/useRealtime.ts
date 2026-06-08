"use client";

import type { RealtimeMessage } from "@/types/delivery";
import { useEffect, useMemo, useRef, useState } from "react";
import { realtimeClient, type RealtimeState } from "@/lib/realtime-client";

type Options = {
  endpoint?: string;
  onMessage?: (message: RealtimeMessage) => void;
  events?: string[];
  enabled?: boolean;
};

export function useRealtime({
  endpoint = "/api/realtime/stream",
  onMessage,
  events = ["realtime"],
  enabled = true,
}: Options = {}) {
  const [status, setStatus] = useState<RealtimeState>("disconnected");
  const [lastMessage, setLastMessage] = useState<RealtimeMessage | null>(null);
  const callbackRef = useRef(onMessage);
  const eventsKey = useMemo(() => events.join("|"), [events]);

  useEffect(() => {
    callbackRef.current = onMessage;
  }, [onMessage]);

  useEffect(() => {
    if (!enabled || typeof window === "undefined") {
      setStatus("disconnected");
      return;
    }

    const activeEvents = eventsKey.split("|").filter(Boolean);
    return realtimeClient.subscribe({
      endpoint,
      events: activeEvents.length > 0 ? activeEvents : ["realtime"],
      onStatus: setStatus,
      onMessage: (message) => {
        setLastMessage(message);
        callbackRef.current?.(message);
      },
    });
  }, [endpoint, eventsKey, enabled]);

  return { status, lastMessage };
}

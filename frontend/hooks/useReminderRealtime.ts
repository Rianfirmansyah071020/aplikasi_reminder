"use client";

import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";

export function useReminderRealtime(onRefresh: () => void | Promise<void>) {
  return useDatabaseRealtime(onRefresh, {
    modules: ["reminder", "delivery_log"],
  });
}

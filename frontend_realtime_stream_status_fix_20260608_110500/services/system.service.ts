import { safeFetch } from "@/lib/api";

export type SystemStatus = {
  app_status: string;
  database_status: string;
  worker_status: string;
  realtime_status: string;
  version: string;
  environment: string;
  uptime_seconds: number;
  go_version: string;
};

export const SystemService = {
  async status(): Promise<SystemStatus> {
    const res = await safeFetch<{ data: SystemStatus }>("/api/system/status");
    return res.data;
  },
};

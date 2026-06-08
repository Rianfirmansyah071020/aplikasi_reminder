import { safeFetch } from "@/lib/api";
import type { DashboardSummary } from "@/types/dashboard";

export const DashboardService = {
  async summary(): Promise<DashboardSummary> {
    const res = await safeFetch<{ data: DashboardSummary }>("/api/dashboard/summary");
    return res.data;
  },
};

import { normalizeListPayload, safeFetch } from "@/lib/api";
import type { DeliveryLog } from "@/types/delivery";

export type AuditLog = {
  id: number;
  instansi_id?: number;
  user_id?: number;
  action: string;
  module: string;
  entity_id?: string;
  ip_address?: string;
  user_agent?: string;
  request_id?: string;
  duration_ms?: number;
  created_at: string;
};

type QueryParams = {
  page?: number;
  limit?: number;
  search?: string;
  status?: string;
  channel?: string;
  module?: string;
  action?: string;
};

function qs(params?: QueryParams) {
  const query = new URLSearchParams();
  Object.entries(params ?? {}).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== "") query.append(key, String(value));
  });
  return query.toString() ? `?${query.toString()}` : "";
}

export const LogService = {
  async auditLogs(params?: QueryParams) {
    const res = await safeFetch<any>(`/api/audit-logs${qs(params)}`);
    return normalizeListPayload<AuditLog>(res);
  },
  async deliveryLogs(params?: QueryParams) {
    const res = await safeFetch<any>(`/api/delivery-logs${qs(params)}`);
    return normalizeListPayload<DeliveryLog>(res);
  },
};

import { normalizeListPayload, safeFetch } from "@/lib/api";
import { ListResponse } from "@/types/api.type";
import { AppSetting, RuntimeSettings } from "@/types/settings";

export const SettingsService = {
  async getAll(params?: { page?: number; limit?: number; search?: string }) {
    const query = new URLSearchParams();
    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);
    const res = await safeFetch<ListResponse<AppSetting>>(
      `/api/settings${query.toString() ? `?${query.toString()}` : ""}`,
    );
    return normalizeListPayload<AppSetting>(res);
  },

  async runtime() {
    const res = await safeFetch<{ data: RuntimeSettings }>("/api/settings/runtime");
    return res.data;
  },

  upsert(data: {
    instansi_id?: number | null;
    setting_key: string;
    setting_value: string;
    value_text?: string;
    use_tenant_scope?: boolean;
  }) {
    return safeFetch("/api/settings", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },
};

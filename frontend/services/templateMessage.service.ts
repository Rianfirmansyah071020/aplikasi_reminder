import {
  TemplateMessage,
  TemplateMessageForm,
  ApiResponse,
} from "@/types/templateMessage";

import { normalizeListPayload, safeFetch } from "@/lib/api";

// ========================
// NORMALIZER
// ========================
function normalizeListResponse(res: any) {
  return normalizeListPayload<TemplateMessage>(res);
}
type TemplateByTypeResponse = {
  code: number;
  message: string;
  data: {
    id: number;
    id_jenis_template: number;
    nama_template: string;
    message: string;
    status: number;
    created_at: string;
    updated_at: string;
  };
};
// ========================
// SERVICE
// ========================
export const TemplateMessageService = {
  async getAll(params?: { page?: number; limit?: number; search?: string; active_only?: boolean }) {
    const query = new URLSearchParams();

    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);
    if (params?.active_only) query.append("active_only", "1");

    const res = await safeFetch<any>(
      `/api/template-messages${query.toString() ? `?${query}` : ""}`,
    );

    return normalizeListResponse(res);
  },

  getById: (id: number) =>
    safeFetch<ApiResponse<TemplateMessage>>(`/api/template-messages/${id}`),

  create: (data: TemplateMessageForm) =>
    safeFetch<ApiResponse<TemplateMessage>>("/api/template-messages", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  update: (id: number, data: Partial<TemplateMessageForm>) =>
    safeFetch<ApiResponse<TemplateMessage>>(`/api/template-messages/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    }),

  delete: (id: number) =>
    safeFetch<ApiResponse<null>>(`/api/template-messages/${id}`, {
      method: "DELETE",
    }),

  getByType(type: number): Promise<TemplateByTypeResponse> {
    return safeFetch<TemplateByTypeResponse>(
      `/api/template-messages/by-type?type=${type}`,
    );
  },
};

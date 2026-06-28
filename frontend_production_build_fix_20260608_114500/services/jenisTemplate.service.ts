import { JenisTemplate, JenisTemplateForm } from "@/types/jenisTemplate";
import { normalizeListPayload, safeFetch } from "@/lib/api";

// ========================
// SERVICE
// ========================
export const JenisTemplateService = {
  async getAll(params?: { page?: number; limit?: number; search?: string; active_only?: boolean }) {
    const query = new URLSearchParams();

    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);
    if (params?.active_only) query.append("active_only", "1");

    const res = await safeFetch<any>(
      `/api/jenis-template${query.toString() ? `?${query.toString()}` : ""}`,
    );

    return normalizeListPayload<JenisTemplate>(res);
  },

  create: (data: JenisTemplateForm) =>
    safeFetch("/api/jenis-template", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  update: (id: number, data: JenisTemplateForm) =>
    safeFetch(`/api/jenis-template/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    }),

  delete: (id: number) =>
    safeFetch(`/api/jenis-template/${id}`, {
      method: "DELETE",
    }),
};

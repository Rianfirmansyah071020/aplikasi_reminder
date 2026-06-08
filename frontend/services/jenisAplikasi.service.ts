import { JenisAplikasi, JenisAplikasiForm } from "@/types/jenisAplikasi";
import { normalizeListPayload, safeFetch } from "@/lib/api";

// ========================
// SERVICE
// ========================
export const JenisAplikasiService = {
  async getAll(params?: { page?: number; limit?: number; search?: string; active_only?: boolean }) {
    const query = new URLSearchParams();

    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);
    if (params?.active_only) query.append("active_only", "1");

    const res = await safeFetch<any>(
      `/api/jenis-aplikasi${query.toString() ? `?${query.toString()}` : ""}`,
    );

    return normalizeListPayload<JenisAplikasi>(res);
  },

  create: (data: JenisAplikasiForm) =>
    safeFetch("/api/jenis-aplikasi", {
      method: "POST",
      body: JSON.stringify(data),
    }),

  update: (id: number, data: JenisAplikasiForm) =>
    safeFetch(`/api/jenis-aplikasi/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    }),

  delete: (id: number) =>
    safeFetch(`/api/jenis-aplikasi/${id}`, {
      method: "DELETE",
    }),
};

import { Petugas, PetugasForm, ApiResponse } from "@/types/petugas";
import { safeFetch } from "@/lib/api";

// ========================
// SERVICE
// ========================
export const PetugasService = {
  async getAll(params?: { page?: number; limit?: number; search?: string }) {
    const query = new URLSearchParams();

    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);

    const url = `/api/petugas${query.toString() ? `?${query.toString()}` : ""}`;

    const res: any = await safeFetch(url);

    return {
      data: res?.data?.data || [],
      meta: {
        page: res?.data?.meta?.page || 1,
        limit: res?.data?.meta?.limit || 10,
        total: res?.data?.meta?.total || 0,
        total_page: res?.data?.meta?.total_page || res?.data?.meta?.pages || 1,
        pages: res?.data?.meta?.pages || res?.data?.meta?.total_page || 1,
      },
    };
  },

  create(data: PetugasForm) {
    return safeFetch<ApiResponse<Petugas>>("/api/petugas", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  update(id: number, data: PetugasForm) {
    return safeFetch<ApiResponse<Petugas>>(`/api/petugas/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
  },

  delete(id: number) {
    return safeFetch<ApiResponse<null>>(`/api/petugas/${id}`, {
      method: "DELETE",
    });
  },
};

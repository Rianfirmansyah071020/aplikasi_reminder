import { Akun, AkunForm, ApiResponse } from "@/types/akun";
import { safeFetch } from "@/lib/api";

export const AkunService = {
  getAll: (): Promise<ApiResponse<Akun[]>> => {
    return safeFetch("/api/akun");
  },

  create: (data: AkunForm) => {
    return safeFetch("/api/akun", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  update: (id: number, data: Partial<AkunForm>) => {
    return safeFetch(`/api/akun/${id}`, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(data),
    });
  },

  delete: (id: number) => {
    return safeFetch(`/api/akun/${id}`, {
      method: "DELETE",
    });
  },

  getById: (id: number) => {
    return safeFetch(`/api/akun/${id}`);
  },

  getByPetugas: (id_petugas: number) =>
    safeFetch<ApiResponse<Akun>>(`/api/akun/by-petugas/${id_petugas}`),
};

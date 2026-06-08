import { safeFetch } from "@/lib/api";
import type { ApiResponse } from "@/types/api.type";
import type { Akun } from "@/types/akun";
import type { Instansi } from "@/types/instansi";
import type { Petugas } from "@/types/petugas";

export type LoginResponse = {
  user: Akun;
  petugas: Petugas;
  instansi: Instansi;
};

export const authService = {
  async login(username: string, password: string) {
    return safeFetch<ApiResponse<LoginResponse>>("/api/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
    });
  },

  async session() {
    return safeFetch<ApiResponse<LoginResponse>>("/api/session", {
      method: "GET",
    });
  },

  async updateProfile(data: { username?: string; nama_petugas?: string; nik_petugas?: string; telepon_petugas?: string }) {
    return safeFetch<ApiResponse<LoginResponse>>("/api/profile", {
      method: "PUT",
      body: JSON.stringify(data),
    });
  },

  async changePassword(data: { current_password: string; new_password: string }) {
    return safeFetch<ApiResponse<{ updated: boolean }>>("/api/profile/password", {
      method: "PUT",
      body: JSON.stringify(data),
    });
  },

  async logout() {
    try {
      await safeFetch<ApiResponse<{ logged_out: boolean }>>("/api/logout", {
        method: "POST",
      });
    } finally {
      // Bersihkan cookie legacy yang dulu tidak HttpOnly.
      document.cookie = "token=; path=/; expires=Thu, 01 Jan 1970 00:00:00 UTC";
      document.cookie = "user=; path=/; expires=Thu, 01 Jan 1970 00:00:00 UTC";
      document.cookie = "petugas=; path=/; expires=Thu, 01 Jan 1970 00:00:00 UTC";
      document.cookie = "instansi=; path=/; expires=Thu, 01 Jan 1970 00:00:00 UTC";
    }
  },
};

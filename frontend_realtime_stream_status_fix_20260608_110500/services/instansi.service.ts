import { Instansi } from "@/types/instansi";
import { ApiResponse, ListResponse } from "@/types/api.type";
import { normalizeListPayload, safeFetch } from "@/lib/api";

type InstansiPayload = Omit<Instansi, "id">;

export function normalizeTelegramToken(token?: string | null) {
  const clean = (token ?? "").trim();
  return clean.toLowerCase().startsWith("bot") ? clean.slice(3).trim() : clean;
}

export const InstansiService = {
  async getAll(params?: { page?: number; limit?: number; search?: string; active_only?: boolean }) {
    const query = new URLSearchParams();
    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);
    if (params?.active_only) query.append("active_only", "1");

    const res = await safeFetch<ListResponse<Instansi>>(
      `/api/instansi${query.toString() ? `?${query.toString()}` : ""}`,
    );
    return normalizeListPayload<Instansi>(res);
  },

  async getById(id: number): Promise<Instansi> {
    const res = await safeFetch<ApiResponse<Instansi>>(`/api/instansi/${id}`);
    return res.data;
  },

  async create(data: InstansiPayload): Promise<void> {
    await safeFetch<{ message: string }>("/api/instansi", {
      method: "POST",
      body: JSON.stringify({ ...data, token_telegram_bot: normalizeTelegramToken(data.token_telegram_bot) }),
    });
  },

  async update(id: number, data: Partial<InstansiPayload>): Promise<void> {
    await safeFetch<{ message: string }>(`/api/instansi/${id}`, {
      method: "PUT",
      body: JSON.stringify({ ...data, token_telegram_bot: data.token_telegram_bot !== undefined ? normalizeTelegramToken(data.token_telegram_bot) : undefined }),
    });
  },


  async testTelegram(id: number, data: { chat_id?: string; message?: string }) {
    const res = await safeFetch<ApiResponse<any>>(`/api/instansi/${id}/test-telegram`, {
      method: "POST",
      body: JSON.stringify(data),
    });
    return res.data;
  },

  async delete(id: number): Promise<void> {
    await safeFetch<{ message: string }>(`/api/instansi/${id}`, {
      method: "DELETE",
    });
  },
};

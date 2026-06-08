import { Contact, ContactForm, ContactTestResponse } from "@/types/contact";
import { CountResponse, ListResponse } from "@/types/api.type";
import { normalizeListPayload, safeFetch } from "@/lib/api";

type ContactPayload = ContactForm;

type ContactQuery = {
  page?: number;
  limit?: number;
  search?: string;
  active_only?: boolean;
  status?: "" | "0" | "1";
  sort_by?: string;
  sort_dir?: "asc" | "desc";
};

export const ContactService = {
  async getAll(params?: ContactQuery) {
    const query = new URLSearchParams();
    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);
    if (params?.active_only) query.append("active_only", "1");
    if (params?.status) query.append("status", params.status);
    if (params?.sort_by) query.append("sort_by", params.sort_by);
    if (params?.sort_dir) query.append("sort_dir", params.sort_dir);

    const res = await safeFetch<ListResponse<Contact>>(
      `/api/contacts${query.toString() ? `?${query}` : ""}`,
    );
    return normalizeListPayload<Contact>(res);
  },

  async create(data: ContactPayload): Promise<void> {
    await safeFetch<{ message: string }>("/api/contacts", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  async update(id: number, data: ContactPayload): Promise<void> {
    await safeFetch<{ message: string }>(`/api/contacts/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
  },

  async delete(id: number): Promise<void> {
    await safeFetch<{ message: string }>(`/api/contacts/${id}`, {
      method: "DELETE",
    });
  },

  async testTelegram(id: number, message?: string): Promise<ContactTestResponse> {
    const res = await safeFetch<{ data: ContactTestResponse }>(`/api/contacts/${id}/test-telegram`, {
      method: "POST",
      body: JSON.stringify({ message: message ?? "" }),
    });
    return res.data;
  },

  async testWhatsApp(id: number, message?: string): Promise<ContactTestResponse> {
    const res = await safeFetch<{ data: ContactTestResponse }>(`/api/contacts/${id}/test-whatsapp`, {
      method: "POST",
      body: JSON.stringify({ message: message ?? "" }),
    });
    return res.data;
  },

  async countAllNoCondition(): Promise<number> {
    const res = await safeFetch<CountResponse>(`/api/contacts/countAllNoCondition`);
    return res.data.total;
  },
};

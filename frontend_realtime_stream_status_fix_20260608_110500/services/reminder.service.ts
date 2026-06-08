import { normalizeListPayload, safeFetch } from "@/lib/api";
import { Reminder, ReminderForm } from "@/types/reminder";
import { CountResponse, ListResponse } from "@/types/api.type";
import type { DeliveryLog, DeliverySummary } from "@/types/delivery";

type ReminderPayload = ReminderForm & { type?: number };

export const ReminderService = {
  async getAll(params?: { page?: number; limit?: number; search?: string; date_from?: string; date_to?: string }) {
    const query = new URLSearchParams();

    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);
    if (params?.date_from) query.append("date_from", params.date_from);
    if (params?.date_to) query.append("date_to", params.date_to);

    const url = `/api/reminders${query.toString() ? `?${query}` : ""}`;
    const res = await safeFetch<ListResponse<Reminder>>(url);

    return normalizeListPayload<Reminder>(res);
  },

  async getById(id: number): Promise<Reminder> {
    const res = await safeFetch<{ data: Reminder }>(`/api/reminders/${id}`);
    return res.data;
  },

  async create(data: ReminderPayload): Promise<void> {
    await safeFetch<{ message: string }>("/api/reminders", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  async update(id: number, data: Partial<ReminderPayload>): Promise<void> {
    await safeFetch<{ message: string }>(`/api/reminders/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
  },

  async delete(id: number): Promise<void> {
    await safeFetch<{ message: string }>(`/api/reminders/${id}`, {
      method: "DELETE",
    });
  },

  async retry(id: number): Promise<void> {
    await safeFetch<{ message: string }>(`/api/reminders/${id}/retry`, { method: "POST" });
  },

  async cancel(id: number): Promise<void> {
    await safeFetch<{ message: string }>(`/api/reminders/${id}/cancel`, { method: "POST" });
  },

  async deliverySummary(): Promise<DeliverySummary> {
    const res = await safeFetch<{ data: DeliverySummary }>(
      `/api/reminders/delivery-summary`,
    );
    return res.data;
  },

  async deliveryLogs(params?: {
    page?: number;
    limit?: number;
    search?: string;
    status?: string;
    channel?: string;
    date_from?: string;
    date_to?: string;
  }) {
    const query = new URLSearchParams();
    if (params?.page) query.append("page", String(params.page));
    if (params?.limit) query.append("limit", String(params.limit));
    if (params?.search) query.append("search", params.search);
    if (params?.date_from) query.append("date_from", params.date_from);
    if (params?.date_to) query.append("date_to", params.date_to);
    if (params?.status) query.append("status", params.status);
    if (params?.channel) query.append("channel", params.channel);

    const url = `/api/reminders/delivery-logs${query.toString() ? `?${query}` : ""}`;
    const res = await safeFetch<ListResponse<DeliveryLog>>(url);
    return normalizeListPayload<DeliveryLog>(res);
  },

  async countAllNoCondition(): Promise<number> {
    const res = await safeFetch<CountResponse>(
      `/api/reminders/countAllNoCondition`,
    );
    return res.data.total;
  },

  async countAllByStatus(status: string): Promise<number> {
    const res = await safeFetch<CountResponse>(
      `/api/reminders/CountReminderByStatus/${status}`,
    );
    return res.data.total;
  },
};

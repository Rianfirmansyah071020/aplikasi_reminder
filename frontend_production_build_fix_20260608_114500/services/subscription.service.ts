import { normalizeListPayload, safeFetch } from "@/lib/api";
import { ListResponse } from "@/types/api.type";
import {
  InstansiSubscription,
  ListResult,
  SubscriptionOverview,
  SubscriptionPayment,
  SubscriptionPlan,
} from "@/types/subscription";

function normalizeListResponse<T>(res: any): ListResult<T> {
  return normalizeListPayload<T>(res);
}

function queryString(params?: { page?: number; limit?: number; search?: string }) {
  const query = new URLSearchParams();
  if (params?.page) query.append("page", String(params.page));
  if (params?.limit) query.append("limit", String(params.limit));
  if (params?.search) query.append("search", params.search);
  return query.toString() ? `?${query.toString()}` : "";
}

export const SubscriptionService = {
  async publicPlans() {
    const res = await safeFetch<any>("/api/public/subscription/plans?limit=100");
    return normalizeListResponse<SubscriptionPlan>(res).data;
  },

  async chatWhatsapp(message?: string) {
    const qs = message ? `?message=${encodeURIComponent(message)}` : "";
    const res = await safeFetch<{ data: { number: string; message: string; url: string } }>(`/api/public/subscription/chat-whatsapp${qs}`);
    return res.data;
  },

  register(data: FormData) {
    return safeFetch("/api/public/subscription/register", {
      method: "POST",
      body: data,
    });
  },

  async plans(params?: { page?: number; limit?: number; search?: string }) {
    const res = await safeFetch<ListResponse<SubscriptionPlan>>(`/api/subscription/plans${queryString(params)}`);
    return normalizeListResponse(res);
  },

  async planDetail(id: number) {
    const res = await safeFetch<{ data: SubscriptionPlan }>(`/api/subscription/plans/${id}`);
    return res.data;
  },

  createPlan(data: Partial<SubscriptionPlan>) {
    return safeFetch("/api/subscription/plans", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  updatePlan(id: number, data: Partial<SubscriptionPlan>) {
    return safeFetch(`/api/subscription/plans/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
  },

  deletePlan(id: number) {
    return safeFetch(`/api/subscription/plans/${id}`, { method: "DELETE" });
  },

  async active() {
    const res = await safeFetch<{ data: SubscriptionOverview }>("/api/subscription/active");
    return res.data;
  },

  async subscriptions(params?: { page?: number; limit?: number; search?: string }) {
    const res = await safeFetch<ListResponse<InstansiSubscription>>(`/api/subscription${queryString(params)}`);
    return normalizeListResponse(res);
  },

  async subscriptionDetail(id: number) {
    const res = await safeFetch<{ data: InstansiSubscription }>(`/api/subscription/${id}`);
    return res.data;
  },

  assign(data: {
    instansi_id: number;
    plan_id: number;
    status: string;
    start_at?: string;
    end_at?: string;
    trial_end_at?: string;
    notes?: string;
  }) {
    return safeFetch("/api/subscription/assign", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  updateSubscription(id: number, data: Record<string, unknown>) {
    return safeFetch(`/api/subscription/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
    });
  },

  deleteSubscription(id: number) {
    return safeFetch(`/api/subscription/${id}`, { method: "DELETE" });
  },

  uploadPaymentProof(subscriptionId: number, data: FormData) {
    return safeFetch(`/api/subscription/${subscriptionId}/payment-proof`, {
      method: "POST",
      body: data,
    });
  },

  async payments(params?: { page?: number; limit?: number; search?: string }) {
    const res = await safeFetch<ListResponse<SubscriptionPayment>>(`/api/subscription/payments${queryString(params)}`);
    return normalizeListResponse(res);
  },

  verifyPayment(id: number, data: { payment_status: "verified" | "rejected" | "pending"; notes?: string }) {
    return safeFetch(`/api/subscription/payments/${id}/verify`, {
      method: "POST",
      body: JSON.stringify(data),
    });
  },
};

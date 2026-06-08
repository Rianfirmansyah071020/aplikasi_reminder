import type { PaginationMeta } from "./api.type";

export type SubscriptionPlan = {
  id: number;
  code: string;
  name: string;
  description: string;
  price_monthly: number;
  price_yearly: number;
  max_contacts: number;
  max_petugas: number;
  max_reminders_per_month: number;
  max_messages_per_day: number;
  max_whatsapp_messages_per_month: number;
  max_telegram_messages_per_month: number;
  can_use_whatsapp: boolean;
  can_use_telegram: boolean;
  can_use_api: boolean;
  status: number;
  created_at?: string;
  updated_at?: string;
};

export type InstansiSubscription = {
  id: number;
  instansi_id: number;
  nama_instansi?: string;
  plan_id: number;
  plan_code?: string;
  plan_name?: string;
  status: "trial" | "active" | "past_due" | "expired" | "cancelled";
  start_at: string;
  end_at?: string | null;
  trial_end_at?: string | null;
  last_payment_at?: string | null;
  next_billing_at?: string | null;
  payment_grace_until?: string | null;
  days_remaining?: number;
  is_access_allowed?: boolean;
  access_block_reason?: string;
  contacts_count?: number;
  petugas_count?: number;
  reminders_created?: number;
  notes?: string;
  created_at?: string;
  updated_at?: string;
};

export type SubscriptionUsage = {
  id?: number;
  instansi_id: number;
  period_ym: string;
  contacts_count: number;
  petugas_count: number;
  reminders_created: number;
  messages_sent: number;
  messages_failed: number;
  whatsapp_sent: number;
  whatsapp_failed: number;
  telegram_sent: number;
  telegram_failed: number;
};

export type ChannelQuota = {
  channel: "whatsapp" | "telegram" | string;
  limit: number;
  used: number;
  remain: number;
};

export type BillingPolicy = {
  grace_days: number;
  expire_check_enabled: boolean;
  block_when_expired: boolean;
};

export type SubscriptionOverview = {
  plan: SubscriptionPlan;
  subscription: InstansiSubscription;
  usage: SubscriptionUsage;
  quotas: Record<string, ChannelQuota>;
  billing: BillingPolicy;
};

export type SubscriptionPayment = {
  id: number;
  subscription_id: number;
  instansi_id: number;
  nama_instansi?: string;
  plan_name?: string;
  amount: number;
  payment_method: string;
  payment_status: "pending" | "verified" | "rejected";
  payment_at?: string | null;
  proof_file_path?: string;
  proof_public_url?: string;
  notes?: string;
  verified_by?: number | null;
  verified_at?: string | null;
  created_at?: string;
  updated_at?: string;
};

export type ListResult<T> = { data: T[]; meta?: PaginationMeta };

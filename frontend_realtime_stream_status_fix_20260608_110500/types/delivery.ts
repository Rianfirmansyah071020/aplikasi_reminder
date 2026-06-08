import type { Reminder } from "@/types/reminder";

export type DeliveryChannel = "whatsapp" | "telegram";
export type DeliveryStatus = "queued" | "sent" | "failed";

export interface DeliverySummary {
  total_reminders: number;
  pending: number;
  processing: number;
  sent: number;
  partial: number;
  failed: number;
  delivery_logs: number;
  messages_sent: number;
  messages_failed: number;
  whatsapp_sent: number;
  whatsapp_failed: number;
  telegram_sent: number;
  telegram_failed: number;
  success_rate: number;
  avg_duration_ms: number;
  last_delivery_at?: string;
}

export interface DeliveryLog {
  id: number;
  reminder_id: number;
  instansi_id: number;
  channel: DeliveryChannel;
  target: string;
  status: DeliveryStatus;
  response_code?: string;
  response_body?: string;
  error_message?: string;
  attempt: number;
  duration_ms: number;
  sent_at?: string;
  created_at: string;
  updated_at?: string;
  reminder?: Reminder;
}

export interface RealtimeMessage<T = unknown> {
  event: string;
  module?: string;
  action?: string;
  instansi_id: number;
  record_id?: number | string;
  payload?: T;
  timestamp?: string;
  sent_at: string;
}

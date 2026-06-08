export type DashboardChartPoint = {
  date: string;
  status: string;
  total: number;
};

export type RecentActivity = {
  id: number;
  action: string;
  module: string;
  entity_id?: string;
  ip_address?: string;
  created_at: string;
};

export type RecentDeliveryLog = {
  id: number;
  reminder_id: number;
  instansi_id: number;
  channel: string;
  destination: string;
  status: string;
  error_message?: string;
  created_at: string;
};

export type DashboardSummary = {
  total_instansi: number;
  total_akun: number;
  total_petugas: number;
  total_contacts: number;
  total_reminder: number;
  reminder_pending: number;
  reminder_processing: number;
  reminder_sent: number;
  reminder_failed: number;
  reminder_cancelled: number;
  success_rate: number;
  failed_rate: number;
  quota_total: number;
  quota_used: number;
  quota_remaining: number;
  subscription_status: string;
  subscription_expired_at?: string | null;
  worker_status: string;
  realtime_status: string;
  recent_activities: RecentActivity[];
  recent_delivery_logs: RecentDeliveryLog[];
  reminder_chart: DashboardChartPoint[];
  delivery_chart: DashboardChartPoint[];
};

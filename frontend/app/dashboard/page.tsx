"use client";

import PageHeader from "@/components/ui/PageHeader";
import { DashboardService } from "@/services/dashboard.service";
import type { DashboardSummary } from "@/types/dashboard";
import { useRealtime } from "@/hooks/useRealtime";
import {
  Activity,
  Bell,
  CheckCircle2,
  Clock3,
  DatabaseZap,
  RefreshCcw,
  Send,
  ShieldCheck,
  Signal,
  Users,
  XCircle,
} from "lucide-react";
import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react";

const emptySummary: DashboardSummary = {
  total_instansi: 0,
  total_akun: 0,
  total_petugas: 0,
  total_contacts: 0,
  total_reminder: 0,
  reminder_pending: 0,
  reminder_processing: 0,
  reminder_sent: 0,
  reminder_failed: 0,
  reminder_cancelled: 0,
  success_rate: 0,
  failed_rate: 0,
  quota_total: 0,
  quota_used: 0,
  quota_remaining: 0,
  subscription_status: "-",
  worker_status: "-",
  realtime_status: "-",
  recent_activities: [],
  recent_delivery_logs: [],
  reminder_chart: [],
  delivery_chart: [],
};


function formatRealtimeBackendStatus(value: string) {
  const normalized = String(value || "").trim().toLowerCase();
  if (["sse_ready", "sse_enabled", "enabled", "ready"].includes(normalized)) return "SSE siap";
  if (["disabled", "sse_disabled"].includes(normalized)) return "SSE nonaktif";
  return value || "-";
}

function formatRealtimeClientStatus(value: string) {
  switch (value) {
    case "connected":
      return "Terhubung";
    case "connecting":
      return "Menghubungkan";
    case "disabled":
      return "Nonaktif";
    case "error":
      return "Stream error";
    case "disconnected":
      return "Terputus";
    default:
      return value || "-";
  }
}

export default function Dashboard() {
  const [summary, setSummary] = useState<DashboardSummary>(emptySummary);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [lastSync, setLastSync] = useState("-");

  const fetchSummary = useCallback(async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await DashboardService.summary();
      setSummary({ ...emptySummary, ...data });
      setLastSync(new Date().toLocaleTimeString("id-ID", { hour: "2-digit", minute: "2-digit" }));
    } catch (err) {
      setError(err instanceof Error ? err.message : "Dashboard gagal dimuat");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchSummary();
  }, [fetchSummary]);

  const realtime = useRealtime({
    onMessage: (message) => {
      if (["reminder.updated", "delivery.updated", "reminder.retry", "reminder.cancelled"].includes(message.event)) {
        fetchSummary();
      }
    },
  });

  const quotaPercentage = useMemo(() => {
    if (!summary.quota_total) return 0;
    return Math.min(100, Math.round((summary.quota_used / summary.quota_total) * 100));
  }, [summary.quota_total, summary.quota_used]);

  return (
    <div className="premium-page space-y-6">
      <PageHeader
        title="Dashboard Manajemen Message"
        subtitle="Ringkasan operasional realtime untuk reminder, delivery, subscription, quota, dan aktivitas user."
        actions={
          <button onClick={fetchSummary} className="premium-button-secondary" disabled={loading}>
            <RefreshCcw size={16} className={loading ? "animate-spin" : ""} />
            {loading ? "Memuat..." : "Refresh"}
          </button>
        }
      />

      {error ? (
        <div className="rounded-2xl border border-rose-200 bg-rose-50 p-4 text-sm font-semibold text-rose-700">{error}</div>
      ) : null}

      <section className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-5">
        <StatCard title="Total Contacts" value={summary.total_contacts} icon={<Users size={22} />} />
        <StatCard title="Total Reminder" value={summary.total_reminder} icon={<Bell size={22} />} />
        <StatCard title="Terkirim" value={summary.reminder_sent} icon={<Send size={22} />} />
        <StatCard title="Pending" value={summary.reminder_pending} icon={<Clock3 size={22} />} />
        <StatCard title="Gagal" value={summary.reminder_failed} icon={<XCircle size={22} />} danger />
      </section>

      <section className="grid grid-cols-1 gap-5 xl:grid-cols-3">
        <div className="premium-card rounded-[1.6rem] p-6 xl:col-span-2">
          <div className="flex flex-col gap-3 md:flex-row md:items-start md:justify-between">
            <div>
              <p className="text-sm font-bold uppercase tracking-[0.22em] text-blue-600">Delivery Performance</p>
              <h2 className="mt-2 text-xl font-black text-slate-950">Kesehatan pengiriman reminder</h2>
              <p className="mt-1 text-sm text-slate-500">Success rate dihitung dari reminder yang sudah diproses.</p>
            </div>
            <div className="rounded-2xl bg-slate-950 px-4 py-3 text-white shadow-lg">
              <p className="text-xs text-slate-300">Last sync</p>
              <p className="text-lg font-bold">{lastSync}</p>
            </div>
          </div>

          <div className="mt-6 grid grid-cols-1 gap-4 md:grid-cols-3">
            <InsightCard icon={<CheckCircle2 size={18} />} label="Success Rate" value={`${summary.success_rate}%`} note="Terkirim dibanding gagal" />
            <InsightCard icon={<Activity size={18} />} label="Failed Rate" value={`${summary.failed_rate}%`} note="Indikator masalah provider" />
            <InsightCard icon={<ShieldCheck size={18} />} label="Tenant Isolation" value="Aktif" note="Data difilter per instansi" />
          </div>

          <div className="mt-8">
            <div className="mb-2 flex items-center justify-between text-sm">
              <span className="font-bold text-slate-700">Quota usage</span>
              <span className="text-slate-500">{summary.quota_used} / {summary.quota_total}</span>
            </div>
            <div className="h-3 overflow-hidden rounded-full bg-slate-100">
              <div className="h-full rounded-full bg-gradient-to-r from-blue-600 to-violet-600" style={{ width: `${quotaPercentage}%` }} />
            </div>
            <p className="mt-2 text-xs text-slate-500">Sisa quota: {summary.quota_remaining}</p>
          </div>
        </div>

        <div className="premium-card rounded-[1.6rem] p-6">
          <p className="text-sm font-bold uppercase tracking-[0.22em] text-blue-600">System Status</p>
          <div className="mt-4 space-y-3">
            <StatusLine icon={<DatabaseZap size={17} />} label="Worker" value={summary.worker_status} />
            <StatusLine icon={<Signal size={17} />} label="Realtime" value={`${formatRealtimeBackendStatus(summary.realtime_status)} / ${formatRealtimeClientStatus(realtime.status)}`} />
            <StatusLine icon={<ShieldCheck size={17} />} label="Subscription" value={summary.subscription_status || "-"} />
          </div>
          <div className="mt-5 rounded-2xl bg-slate-950 p-4 text-white">
            <p className="text-xs uppercase tracking-[0.2em] text-slate-400">Reminder Queue</p>
            <div className="mt-3 grid grid-cols-3 gap-2 text-center">
              <MiniBox label="Process" value={summary.reminder_processing} />
              <MiniBox label="Cancel" value={summary.reminder_cancelled} />
              <MiniBox label="Tenant" value={summary.total_instansi} />
            </div>
          </div>
        </div>
      </section>

      <section className="grid grid-cols-1 gap-5 xl:grid-cols-2">
        <ActivityList title="Aktivitas Terbaru" items={summary.recent_activities.map((item) => ({ id: item.id, title: item.action, subtitle: `${item.module || "system"} • ${formatDate(item.created_at)}` }))} />
        <ActivityList title="Delivery Log Terbaru" items={summary.recent_delivery_logs.map((item) => ({ id: item.id, title: `${item.channel} • ${item.status}`, subtitle: `${item.destination || "-"} • ${formatDate(item.created_at)}` }))} />
      </section>
    </div>
  );
}

function StatCard({ title, value, icon, danger }: { title: string; value: number; icon: ReactNode; danger?: boolean }) {
  return (
    <div className="premium-card rounded-[1.4rem] p-5">
      <div className="flex items-center justify-between gap-4">
        <div>
          <p className="text-sm font-semibold text-slate-500">{title}</p>
          <p className="mt-2 text-3xl font-black text-slate-950">{value}</p>
        </div>
        <div className={`rounded-2xl p-3 text-white shadow-lg ${danger ? "bg-rose-600" : "bg-blue-600"}`}>{icon}</div>
      </div>
    </div>
  );
}

function InsightCard({ icon, label, value, note }: { icon: ReactNode; label: string; value: string; note: string }) {
  return (
    <div className="rounded-2xl border border-slate-200 bg-white/80 p-4">
      <div className="flex items-center gap-2 text-blue-600">{icon}<span className="text-sm font-bold text-slate-700">{label}</span></div>
      <p className="mt-3 text-2xl font-black text-slate-950">{value}</p>
      <p className="mt-1 text-xs text-slate-500">{note}</p>
    </div>
  );
}

function StatusLine({ icon, label, value }: { icon: ReactNode; label: string; value: string }) {
  return (
    <div className="flex items-center justify-between gap-3 rounded-2xl border border-slate-200 bg-white/80 px-4 py-3 text-sm">
      <span className="flex items-center gap-2 font-bold text-slate-700">{icon}{label}</span>
      <span className="rounded-full bg-emerald-50 px-3 py-1 text-xs font-black text-emerald-700">{value}</span>
    </div>
  );
}

function MiniBox({ label, value }: { label: string; value: number }) {
  return (
    <div className="rounded-xl bg-white/10 p-3">
      <p className="text-lg font-black">{value}</p>
      <p className="text-[0.65rem] uppercase tracking-widest text-slate-400">{label}</p>
    </div>
  );
}

function ActivityList({ title, items }: { title: string; items: { id: number; title: string; subtitle: string }[] }) {
  return (
    <div className="premium-card rounded-[1.6rem] p-6">
      <h2 className="text-lg font-black text-slate-950">{title}</h2>
      <div className="mt-4 space-y-3">
        {items.length === 0 ? <p className="text-sm text-slate-500">Belum ada data.</p> : items.map((item) => (
          <div key={item.id} className="rounded-2xl border border-slate-200 bg-white/80 p-4">
            <p className="text-sm font-bold text-slate-800">{item.title}</p>
            <p className="mt-1 text-xs text-slate-500">{item.subtitle}</p>
          </div>
        ))}
      </div>
    </div>
  );
}

function formatDate(value?: string) {
  if (!value) return "-";
  return new Date(value).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}

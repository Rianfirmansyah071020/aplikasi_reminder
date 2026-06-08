"use client";

import { useCallback, useEffect, useMemo, useState } from "react";
import Modal from "@/components/modal/Modal";
import DataDetailModal from "@/components/ui/DataDetailModal";
import IconButton from "@/components/ui/IconButton";
import PageHeader from "@/components/ui/PageHeader";
import HydrationSafeInput from "@/components/ui/HydrationSafeInput";
import FormReminder from "@/app/dashboard/reminder/FormReminder";
import { ReminderService } from "@/services/reminder.service";
import FilterJumlahData from "@/components/filter/FilterJumlahData";
import Swal from "sweetalert2";
import { notifyError, notifySuccess } from "@/lib/error";
import type { DeliveryLog, DeliverySummary } from "@/types/delivery";
import { useReminderRealtime } from "@/hooks/useReminderRealtime";
import { ActionButtonGroup, DataTableShell, EmptyTableRow, LoadingTableRow, Pagination, StatusBadge } from "@/components/ui/DataTable";
import {
  Activity,
  CalendarX,
  Clock3,
  Eye,
  Pencil,
  Plus,
  RefreshCcw,
  Send,
  ShieldAlert,
  Signal,
  TimerReset,
  Trash2,
  XCircle,
} from "lucide-react";

const emptySummary: DeliverySummary = {
  total_reminders: 0,
  pending: 0,
  processing: 0,
  sent: 0,
  partial: 0,
  failed: 0,
  delivery_logs: 0,
  messages_sent: 0,
  messages_failed: 0,
  whatsapp_sent: 0,
  whatsapp_failed: 0,
  telegram_sent: 0,
  telegram_failed: 0,
  success_rate: 0,
  avg_duration_ms: 0,
};

export default function ReminderPage() {
  const [data, setData] = useState<any[]>([]);
  const [logs, setLogs] = useState<DeliveryLog[]>([]);
  const [summary, setSummary] = useState<DeliverySummary>(emptySummary);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [dateFrom, setDateFrom] = useState("");
  const [dateTo, setDateTo] = useState("");
  const [loading, setLoading] = useState(false);
  const [monitorLoading, setMonitorLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [detailData, setDetailData] = useState<any | null>(null);
  const [editData, setEditData] = useState<any | null>(null);

  const totalPageSafe = totalPage || 1;

  useEffect(() => {
    const handler = setTimeout(() => setDebouncedSearch(search), 300);
    return () => clearTimeout(handler);
  }, [search]);

  useEffect(() => {
    setPage(1);
  }, [debouncedSearch, dateFrom, dateTo, limit]);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      const res = await ReminderService.getAll({
        page,
        limit,
        search: debouncedSearch,
        date_from: dateFrom,
        date_to: dateTo,
      });
      setData(Array.isArray(res.data) ? res.data : []);
      setTotal(res.meta?.total ?? 0);
      setTotalPage(res.meta?.pages ?? res.meta?.total_page ?? 1);
    } catch (err) {
      console.error(err);
      setData([]);
      setTotal(0);
      setTotalPage(1);
    } finally {
      setLoading(false);
    }
  }, [page, limit, debouncedSearch, dateFrom, dateTo]);

  const fetchMonitoring = useCallback(async () => {
    try {
      setMonitorLoading(true);
      const [summaryRes, logRes] = await Promise.all([
        ReminderService.deliverySummary(),
        ReminderService.deliveryLogs({ page: 1, limit: 8 }),
      ]);
      setSummary(summaryRes);
      setLogs(logRes.data ?? []);
    } catch (err) {
      console.error(err);
    } finally {
      setMonitorLoading(false);
    }
  }, []);

  useEffect(() => { void fetchData(); }, [fetchData]);
  useEffect(() => { void fetchMonitoring(); }, [fetchMonitoring]);

  const loadData = useCallback(async () => {
    await Promise.all([fetchData(), fetchMonitoring()]);
  }, [fetchData, fetchMonitoring]);

  const handleRealtimeMessage = useCallback(() => {
    void loadData();
  }, [loadData]);

  const realtime = useReminderRealtime(handleRealtimeMessage);

  const handleSubmit = async (form: any) => {
    try {
      if (editData) await ReminderService.update(editData.id_reminder, form);
      else await ReminderService.create(form);
      setOpen(false);
      setEditData(null);
      await loadData();
      notifySuccess("Reminder berhasil disimpan");
    } catch (error) {
      notifyError(error, "Gagal menyimpan data");
    }
  };

  const handleDelete = async (id: number) => {
    const result = await Swal.fire({
      title: "Yakin ingin hapus?",
      text: "Data tidak bisa dikembalikan!",
      icon: "warning",
      showCancelButton: true,
      confirmButtonColor: "#d33",
      cancelButtonColor: "#6b7280",
      confirmButtonText: "Ya, hapus!",
      cancelButtonText: "Batal",
    });
    if (!result.isConfirmed) return;
    try {
      await ReminderService.delete(id);
      notifySuccess("Data berhasil dihapus");
      await loadData();
    } catch (error) {
      notifyError(error, "Gagal menghapus data");
    }
  };

  const realtimeLabel = useMemo(() => {
    switch (realtime.status) {
      case "connected": return "Realtime aktif";
      case "connecting": return "Menghubungkan";
      case "error": return "Realtime reconnect";
      default: return "Realtime mati";
    }
  }, [realtime.status]);

  return (
    <main className="premium-page dashboard-macbook-page space-y-6 p-0">
      <PageHeader
        title="Monitoring & Manajemen Reminder"
        subtitle="Pantau antrian, status pengiriman per channel, rasio sukses, durasi gateway, dan log error secara realtime."
        eyebrow={realtimeLabel}
        icon={<Signal size={14} />}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <IconButton label="Muat ulang" icon={<RefreshCcw size={17} className={loading || monitorLoading ? "animate-spin" : ""} />} onClick={loadData} disabled={loading || monitorLoading} variant="secondary" />
            <IconButton label="Tambah reminder" icon={<Plus size={18} />} onClick={() => { setEditData(null); setOpen(true); }} variant="primary" />
          </div>
        }
      />

      <section className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-5">
        <MonitorCard title="Pending" value={summary.pending} icon={<Clock3 size={20} />} />
        <MonitorCard title="Processing" value={summary.processing} icon={<TimerReset size={20} />} />
        <MonitorCard title="Terkirim" value={summary.sent} icon={<Send size={20} />} />
        <MonitorCard title="Partial" value={summary.partial} icon={<Activity size={20} />} />
        <MonitorCard title="Gagal" value={summary.failed} icon={<XCircle size={20} />} />
      </section>

      <section className="grid grid-cols-1 gap-5 xl:grid-cols-[0.9fr_1.1fr]">
        <div className="macbook-card rounded-[1.6rem] p-5">
          <div className="mb-4 macbook-window-dots" aria-hidden="true"><span /><span /><span /></div>
          <div className="flex items-start justify-between gap-4">
            <div>
              <p className="text-xs font-black uppercase tracking-[0.2em] text-blue-600">Delivery Health</p>
              <h2 className="mt-2 text-xl font-black text-slate-950">Success Rate {summary.success_rate.toFixed(1)}%</h2>
              <p className="mt-1 text-sm text-slate-500">{summary.messages_sent.toLocaleString("id-ID")} pesan sukses, {summary.messages_failed.toLocaleString("id-ID")} gagal.</p>
            </div>
            <span className="macbook-icon-token"><ShieldAlert size={22} /></span>
          </div>
          <div className="mt-5 h-3 overflow-hidden rounded-full bg-slate-100">
            <div className="h-full rounded-full bg-gradient-to-r from-blue-500 to-violet-500 transition-all" style={{ width: `${Math.min(summary.success_rate, 100)}%` }} />
          </div>
          <div className="mt-5 grid grid-cols-2 gap-3 text-sm">
            <MiniMetric label="WA sukses" value={summary.whatsapp_sent} />
            <MiniMetric label="WA gagal" value={summary.whatsapp_failed} />
            <MiniMetric label="TG sukses" value={summary.telegram_sent} />
            <MiniMetric label="TG gagal" value={summary.telegram_failed} />
          </div>
        </div>

        <div className="macbook-card rounded-[1.6rem] p-5">
          <div className="mb-4 flex items-center justify-between gap-3">
            <div>
              <p className="text-xs font-black uppercase tracking-[0.2em] text-blue-600">Recent Delivery Logs</p>
              <h2 className="text-xl font-black text-slate-950">Log pengiriman terbaru</h2>
            </div>
            <span className="rounded-full border border-slate-200 bg-white px-3 py-1 text-xs font-bold text-slate-600">Avg {Math.round(summary.avg_duration_ms || 0)} ms</span>
          </div>

          <div className="max-h-[25rem] space-y-2 overflow-auto pr-1">
            {logs.length === 0 ? (
              <div className="macbook-soft-panel rounded-2xl p-4 text-sm text-slate-500">Belum ada log pengiriman.</div>
            ) : (
              logs.map((log) => (
                <div key={log.id} className="macbook-panel grid gap-3 rounded-2xl p-3 md:grid-cols-[1fr_auto]">
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="rounded-full bg-blue-50 px-2.5 py-1 text-[0.68rem] font-black uppercase text-blue-700 ring-1 ring-blue-100">{log.channel}</span>
                      <span className={`rounded-full px-2.5 py-1 text-[0.68rem] font-black uppercase ring-1 ${getStatusColor(log.status)}`}>{log.status}</span>
                      <span className="text-xs text-slate-400">#{log.reminder_id}</span>
                    </div>
                    <p className="mt-2 truncate text-sm font-bold text-slate-900">{log.reminder?.name || log.target}</p>
                    <p className="truncate text-xs text-slate-500">{log.error_message || log.response_body || "Gateway response normal"}</p>
                  </div>
                  <div className="text-left text-xs text-slate-500 md:text-right">
                    <p>{formatDateTime(log.created_at)}</p>
                    <p>{log.duration_ms || 0} ms</p>
                  </div>
                </div>
              ))
            )}
          </div>
        </div>
      </section>

      <DataTableShell
        title="Daftar Reminder"
        subtitle={`Total ${total.toLocaleString("id-ID")} data reminder.`}
        toolbar={
          <div className="grid w-full grid-cols-1 gap-2 sm:grid-cols-2 xl:grid-cols-[minmax(16rem,22rem)_10rem_10rem_auto_auto]">
            <HydrationSafeInput placeholder="Cari nama, phone, pesan, status..." value={search} onChange={(e) => setSearch(e.target.value)} className="input-premium" aria-label="Cari reminder" />
            <HydrationSafeInput type="date" value={dateFrom} onChange={(e) => setDateFrom(e.target.value)} className="input-premium" title="Tanggal awal" aria-label="Tanggal awal" />
            <HydrationSafeInput type="date" value={dateTo} onChange={(e) => setDateTo(e.target.value)} className="input-premium" title="Tanggal akhir" aria-label="Tanggal akhir" />
            <FilterJumlahData value={limit} onChange={setLimit} />
            {(dateFrom || dateTo) ? <IconButton label="Bersihkan filter tanggal" icon={<CalendarX size={17} />} onClick={() => { setDateFrom(""); setDateTo(""); }} variant="ghost" /> : null}
          </div>
        }
        footer={<Pagination page={page} totalPage={totalPageSafe} total={total} limit={limit} onChange={setPage} />}
      >
        <table className="datatable-table">
          <thead>
            <tr>
              <th>No</th>
              <th>Contact</th>
              <th>Phone</th>
              <th>Pesan</th>
              <th>Jadwal</th>
              <th>Status</th>
              <th className="text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <LoadingTableRow colSpan={7} />
            ) : data.length === 0 ? (
              <EmptyTableRow colSpan={7} message="Tidak ada data reminder" />
            ) : (
              data.map((item, i) => (
                <tr key={item.id_reminder}>
                  <td className="font-black text-slate-800">{(page - 1) * limit + i + 1}</td>
                  <td className="datatable-cell-wrap">
                    <p className="font-bold text-slate-950">{item.name || "-"}</p>
                    <p className="text-xs text-slate-500">ID Contact: {item.id_contact}</p>
                  </td>
                  <td className="text-slate-700">{item.phone || "-"}</td>
                  <td className="datatable-cell-wrap text-slate-700"><span className="line-clamp-4">{item.pesan_reminder || "-"}</span></td>
                  <td className="whitespace-nowrap text-slate-700">{formatDate(item.waktu_kirim_reminder)}</td>
                  <td><StatusBadge status={item.status_reminder} /></td>
                  <td className="text-right">
                    <ActionButtonGroup>
                      <IconButton label="Detail reminder" icon={<Eye size={16} />} onClick={() => setDetailData(item)} variant="ghost" />
                      <IconButton label="Edit reminder" icon={<Pencil size={16} />} onClick={() => { setEditData(item); setOpen(true); }} variant="warning" />
                      <IconButton label="Hapus reminder" icon={<Trash2 size={16} />} onClick={() => handleDelete(item.id_reminder)} variant="danger" />
                    </ActionButtonGroup>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </DataTableShell>

      <DataDetailModal open={!!detailData} title="Detail Reminder" subtitle="Informasi lengkap dari baris tabel yang dipilih." raw={detailData} onClose={() => setDetailData(null)} />
      <Modal isOpen={open} onClose={() => { setOpen(false); setEditData(null); }}>
        <FormReminder onSubmit={handleSubmit} initialData={editData} />
      </Modal>
    </main>
  );
}

function MonitorCard({ title, value, icon }: { title: string; value: number; icon: React.ReactNode }) {
  return (
    <div className="macbook-card rounded-[1.4rem] p-5">
      <div className="mb-4 macbook-window-dots" aria-hidden="true"><span /><span /><span /></div>
      <div className="flex items-center justify-between gap-3">
        <div>
          <p className="text-sm font-bold text-slate-500">{title}</p>
          <h3 className="mt-2 text-3xl font-black tracking-tight text-slate-950">{value.toLocaleString("id-ID")}</h3>
        </div>
        <span className="macbook-icon-token">{icon}</span>
      </div>
    </div>
  );
}

function MiniMetric({ label, value }: { label: string; value: number }) {
  return (
    <div className="macbook-panel rounded-2xl p-3">
      <p className="text-xs font-bold text-slate-500">{label}</p>
      <p className="mt-1 text-xl font-black text-slate-950">{value.toLocaleString("id-ID")}</p>
    </div>
  );
}

function getStatusColor(status: string) {
  switch (status) {
    case "send":
    case "sent":
      return "bg-emerald-100 text-emerald-700 ring-emerald-200";
    case "processing":
      return "bg-blue-100 text-blue-700 ring-blue-200";
    case "pending":
      return "bg-amber-100 text-amber-700 ring-amber-200";
    case "partial":
      return "bg-violet-100 text-violet-700 ring-violet-200";
    case "failed":
      return "bg-rose-100 text-rose-700 ring-rose-200";
    default:
      return "bg-slate-100 text-slate-600 ring-slate-200";
  }
}

function formatDate(date?: string) {
  if (!date) return "-";
  return new Date(date).toLocaleDateString("id-ID", { day: "2-digit", month: "short", year: "numeric" });
}

function formatDateTime(date?: string) {
  if (!date) return "-";
  return new Date(date).toLocaleString("id-ID", { day: "2-digit", month: "short", hour: "2-digit", minute: "2-digit" });
}

"use client";

import { useCallback, useEffect, useState } from "react";
import PageHeader from "@/components/ui/PageHeader";
import DataDetailModal from "@/components/ui/DataDetailModal";
import IconButton from "@/components/ui/IconButton";
import { DataTableShell, EmptyTableRow, LoadingTableRow, Pagination, StatusBadge } from "@/components/ui/DataTable";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";
import { LogService } from "@/services/log.service";
import type { DeliveryLog } from "@/types/delivery";
import { Eye, RefreshCcw, Search } from "lucide-react";

export default function DeliveryLogsPage() {
  const [rows, setRows] = useState<DeliveryLog[]>([]);
  const [page, setPage] = useState(1);
  const [limit] = useState(10);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);
  const [search, setSearch] = useState("");
  const [status, setStatus] = useState("");
  const [channel, setChannel] = useState("");
  const [loading, setLoading] = useState(false);
  const [detailData, setDetailData] = useState<DeliveryLog | null>(null);

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await LogService.deliveryLogs({ page, limit, search, status, channel });
      setRows(Array.isArray(res.data) ? res.data : []);
      setTotal(res.meta?.total ?? res.data.length);
      setTotalPage(res.meta?.total_page ?? res.meta?.pages ?? 1);
    } finally {
      setLoading(false);
    }
  }, [page, limit, search, status, channel]);

  useEffect(() => {
    const timer = window.setTimeout(fetchData, 250);
    return () => window.clearTimeout(timer);
  }, [fetchData]);

  useDatabaseRealtime(() => { void fetchData(); }, { modules: ["reminder", "delivery_logs"] });

  return (
    <main className="premium-page space-y-6">
      <PageHeader
        title="Delivery Logs"
        subtitle="Monitor percobaan pengiriman WhatsApp/Telegram, status provider, attempt, durasi, dan error message."
        actions={<IconButton label="Muat ulang delivery log" icon={<RefreshCcw size={17} className={loading ? "animate-spin" : ""} />} onClick={fetchData} disabled={loading} variant="secondary" />}
      />
      <DataTableShell
        title="Log Pengiriman"
        subtitle={`Total ${total.toLocaleString("id-ID")} log pengiriman.`}
        toolbar={<div className="grid w-full grid-cols-1 gap-2 md:grid-cols-[minmax(16rem,22rem)_12rem_12rem]"><label className="relative"><Search className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" size={16} /><input className="input-premium w-full pl-9" placeholder="Cari tujuan/error..." value={search} onChange={(e) => { setPage(1); setSearch(e.target.value); }} /></label><select className="input-premium" value={status} onChange={(e) => { setPage(1); setStatus(e.target.value); }}><option value="">Semua status</option><option value="sent">Sent</option><option value="failed">Failed</option></select><select className="input-premium" value={channel} onChange={(e) => { setPage(1); setChannel(e.target.value); }}><option value="">Semua channel</option><option value="whatsapp">WhatsApp</option><option value="telegram">Telegram</option></select></div>}
        footer={<Pagination page={page} totalPage={totalPage} total={total} limit={limit} onChange={setPage} />}
      >
        <table className="datatable-table">
          <thead><tr><th>Waktu</th><th>Channel</th><th>Tujuan</th><th>Status</th><th>Attempt</th><th>Durasi</th><th>Error</th><th className="text-right">Aksi</th></tr></thead>
          <tbody>
            {loading ? <LoadingTableRow colSpan={8} /> : rows.length === 0 ? <EmptyTableRow colSpan={8} /> : rows.map((item) => (
              <tr key={item.id}>
                <td className="whitespace-nowrap text-xs text-slate-500">{formatDate(item.created_at)}</td>
                <td className="font-bold capitalize text-slate-900">{item.channel}</td>
                <td className="datatable-cell-wrap">{item.target || "-"}</td>
                <td><StatusBadge status={item.status} /></td>
                <td>{item.attempt}</td>
                <td>{item.duration_ms} ms</td>
                <td className="datatable-cell-wrap text-rose-600">{item.error_message || "-"}</td>
                <td className="text-right"><IconButton label="Detail delivery log" icon={<Eye size={16} />} onClick={() => setDetailData(item)} variant="ghost" /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </DataTableShell>
      <DataDetailModal open={!!detailData} title="Detail Delivery Log" raw={detailData} onClose={() => setDetailData(null)} />
    </main>
  );
}

function formatDate(value?: string) {
  if (!value) return "-";
  return new Date(value).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}

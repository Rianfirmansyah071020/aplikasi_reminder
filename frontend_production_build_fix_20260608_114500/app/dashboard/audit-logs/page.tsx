"use client";

import { useCallback, useEffect, useState } from "react";
import PageHeader from "@/components/ui/PageHeader";
import DataDetailModal from "@/components/ui/DataDetailModal";
import IconButton from "@/components/ui/IconButton";
import { DataTableShell, EmptyTableRow, LoadingTableRow, Pagination } from "@/components/ui/DataTable";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";
import { LogService, type AuditLog } from "@/services/log.service";
import { Eye, RefreshCcw, Search } from "lucide-react";

export default function AuditLogsPage() {
  const [rows, setRows] = useState<AuditLog[]>([]);
  const [page, setPage] = useState(1);
  const [limit] = useState(10);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);
  const [search, setSearch] = useState("");
  const [loading, setLoading] = useState(false);
  const [detailData, setDetailData] = useState<AuditLog | null>(null);

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const res = await LogService.auditLogs({ page, limit, search });
      setRows(Array.isArray(res.data) ? res.data : []);
      setTotal(res.meta?.total ?? res.data.length);
      setTotalPage(res.meta?.total_page ?? res.meta?.pages ?? 1);
    } finally {
      setLoading(false);
    }
  }, [page, limit, search]);

  useEffect(() => {
    const timer = window.setTimeout(fetchData, 250);
    return () => window.clearTimeout(timer);
  }, [fetchData]);

  useDatabaseRealtime(() => { void fetchData(); }, { modules: ["audit_logs", "access", "settings"] });

  return (
    <main className="premium-page space-y-6">
      <PageHeader
        title="Audit Logs"
        subtitle="Pantau aktivitas create, update, delete, dan perubahan penting di sistem dengan tampilan table responsive."
        actions={<IconButton label="Muat ulang audit log" icon={<RefreshCcw size={17} className={loading ? "animate-spin" : ""} />} onClick={fetchData} disabled={loading} variant="secondary" />}
      />
      <DataTableShell
        title="Riwayat Aktivitas"
        subtitle={`Total ${total.toLocaleString("id-ID")} aktivitas tercatat.`}
        toolbar={<label className="relative w-full sm:w-80"><Search className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" size={16} /><input className="input-premium w-full pl-9" placeholder="Cari aksi, modul, IP..." value={search} onChange={(e) => { setPage(1); setSearch(e.target.value); }} /></label>}
        footer={<Pagination page={page} totalPage={totalPage} total={total} limit={limit} onChange={setPage} />}
      >
        <table className="datatable-table">
          <thead><tr><th>Waktu</th><th>Module</th><th>Action</th><th>User</th><th>IP</th><th>Durasi</th><th className="text-right">Aksi</th></tr></thead>
          <tbody>
            {loading ? <LoadingTableRow colSpan={7} /> : rows.length === 0 ? <EmptyTableRow colSpan={7} /> : rows.map((item) => (
              <tr key={item.id}>
                <td className="whitespace-nowrap text-xs text-slate-500">{formatDate(item.created_at)}</td>
                <td><span className="rounded-full bg-blue-50 px-3 py-1 text-xs font-bold text-blue-700">{item.module || "system"}</span></td>
                <td className="datatable-cell-wrap font-semibold text-slate-700">{item.action}</td>
                <td>{item.user_id || "-"}</td>
                <td className="font-mono text-xs text-slate-600">{item.ip_address || "-"}</td>
                <td>{item.duration_ms ?? 0} ms</td>
                <td className="text-right"><IconButton label="Detail audit log" icon={<Eye size={16} />} onClick={() => setDetailData(item)} variant="ghost" /></td>
              </tr>
            ))}
          </tbody>
        </table>
      </DataTableShell>
      <DataDetailModal open={!!detailData} title="Detail Audit Log" raw={detailData} onClose={() => setDetailData(null)} />
    </main>
  );
}

function formatDate(value?: string) {
  if (!value) return "-";
  return new Date(value).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}

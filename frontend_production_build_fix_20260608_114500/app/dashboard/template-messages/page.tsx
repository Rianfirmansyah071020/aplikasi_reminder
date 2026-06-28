"use client";

import { useCallback, useEffect, useState } from "react";
import Modal from "@/components/modal/Modal";
import DataDetailModal from "@/components/ui/DataDetailModal";
import IconButton from "@/components/ui/IconButton";
import PageHeader from "@/components/ui/PageHeader";
import FormTemplateMessage from "@/app/dashboard/template-messages/FormTemplateMessage";
import FilterJumlahData from "@/components/filter/FilterJumlahData";
import { ActionButtonGroup, DataTableShell, EmptyTableRow, LoadingTableRow, Pagination, StatusBadge } from "@/components/ui/DataTable";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";
import { TemplateMessageService } from "@/services/templateMessage.service";
import type { TemplateMessage } from "@/types/templateMessage";
import Swal from "sweetalert2";
import { notifyError, notifySuccess } from "@/lib/error";
import { Eye, FileText, Pencil, Plus, RefreshCcw, Trash2 } from "lucide-react";

export default function TemplateMessagesPage() {
  const [data, setData] = useState<TemplateMessage[]>([]);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [loading, setLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [detailData, setDetailData] = useState<TemplateMessage | null>(null);
  const [editData, setEditData] = useState<TemplateMessage | null>(null);

  const totalPageSafe = totalPage || 1;

  useEffect(() => {
    const handler = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(handler);
  }, [search]);

  useEffect(() => { setPage(1); }, [debouncedSearch, limit]);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      const res = await TemplateMessageService.getAll({ page, limit, search: debouncedSearch });
      setData(Array.isArray(res?.data) ? res.data : []);
      setTotal(res?.meta?.total ?? 0);
      setTotalPage(res?.meta?.total_page ?? res?.meta?.pages ?? 1);
    } catch (error) {
      console.error(error);
      setData([]);
      setTotal(0);
      setTotalPage(1);
    } finally {
      setLoading(false);
    }
  }, [page, limit, debouncedSearch]);

  useEffect(() => { fetchData(); }, [fetchData]);
  useDatabaseRealtime(() => { void fetchData(); }, { modules: ["template_message"] });

  const handleSubmit = async (form: any) => {
    try {
      const payload = { id_jenis_template: form.id_jenis_template, message: form.message, status: form.status };
      if (editData) {
        await TemplateMessageService.update(editData.id, payload);
      } else {
        await TemplateMessageService.create(payload);
      }
      setOpen(false);
      setEditData(null);
      await fetchData();
      notifySuccess("Template message berhasil disimpan");
    } catch (error) {
      notifyError(error, "Gagal menyimpan template message");
    }
  };

  const handleDelete = async (id: number) => {
    const result = await Swal.fire({ title: "Yakin ingin hapus?", text: "Data tidak bisa dikembalikan!", icon: "warning", showCancelButton: true, confirmButtonColor: "#d33", cancelButtonColor: "#6b7280", confirmButtonText: "Ya, hapus!", cancelButtonText: "Batal" });
    if (!result.isConfirmed) return;
    try {
      await TemplateMessageService.delete(id);
      notifySuccess("Template message berhasil dihapus");
      await fetchData();
    } catch (error) {
      notifyError(error, "Gagal menghapus template message");
    }
  };

  return (
    <main className="premium-page space-y-6">
      <PageHeader
        title="Manajemen Template Message"
        subtitle="Kelola isi pesan template, relasi jenis template, status aktif, dan struktur pesan otomatis."
        eyebrow="Template Center"
        icon={<FileText size={14} />}
        actions={
          <div className="flex flex-wrap items-center gap-2">
          <IconButton label="Muat ulang" icon={<RefreshCcw size={17} className={loading ? "animate-spin" : ""} />} onClick={fetchData} disabled={loading} variant="secondary" />
          <IconButton label="Tambah template message" icon={<Plus size={18} />} onClick={() => { setEditData(null); setOpen(true); }} variant="primary" />
        </div>
        }
      />

      <DataTableShell
        title="Daftar Template Message"
        subtitle={`Total ${total.toLocaleString("id-ID")} template pesan.`}
        toolbar={
          <div className="grid w-full grid-cols-1 gap-2 sm:grid-cols-[minmax(16rem,24rem)_auto]">
            <input suppressHydrationWarning placeholder="Cari jenis template atau isi pesan..." value={search} onChange={(event) => setSearch(event.target.value)} className="input-premium" />
            <FilterJumlahData value={limit} onChange={setLimit} />
          </div>
        }
        footer={<Pagination page={page} totalPage={totalPageSafe} total={total} limit={limit} onChange={setPage} />}
      >
        <table className="datatable-table">
          <thead>
            <tr><th>No</th><th>Jenis Template</th><th>Pesan</th><th>Status</th><th>Created</th><th>Updated</th><th className="text-right">Aksi</th></tr>
          </thead>
          <tbody>
            {loading ? <LoadingTableRow colSpan={7} /> : data.length === 0 ? <EmptyTableRow colSpan={7} message="Tidak ada template message" /> : data.map((item, index) => (
              <tr key={item.id}>
                <td className="font-black text-slate-800">{(page - 1) * limit + index + 1}</td>
                <td className="datatable-cell-wrap font-bold text-slate-950">{item.nama_template || item.type || "-"}</td>
                <td className="datatable-cell-wrap text-slate-600"><span className="line-clamp-4">{item.message || "-"}</span></td>
                <td><StatusBadge status={item.status} /></td>
                <td className="whitespace-nowrap text-xs text-slate-500">{formatDate(item.created_at)}</td>
                <td className="whitespace-nowrap text-xs text-slate-500">{formatDate(item.updated_at)}</td>
                <td className="text-right">
                  <ActionButtonGroup>
                    <IconButton label="Detail" icon={<Eye size={16} />} onClick={() => setDetailData(item)} variant="ghost" />
                    <IconButton label="Edit" icon={<Pencil size={16} />} onClick={() => { setEditData(item); setOpen(true); }} variant="warning" />
                    <IconButton label="Hapus" icon={<Trash2 size={16} />} onClick={() => handleDelete(item.id)} variant="danger" />
                  </ActionButtonGroup>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </DataTableShell>

      <DataDetailModal open={!!detailData} title="Detail Template Message" subtitle="Informasi lengkap dari baris tabel yang dipilih." raw={detailData} onClose={() => setDetailData(null)} />
      <Modal isOpen={open} onClose={() => { setOpen(false); setEditData(null); }}>
        <FormTemplateMessage onSubmit={handleSubmit} initialData={editData} />
      </Modal>
    </main>
  );
}

function formatDate(value?: string) {
  if (!value) return "-";
  return new Date(value).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}

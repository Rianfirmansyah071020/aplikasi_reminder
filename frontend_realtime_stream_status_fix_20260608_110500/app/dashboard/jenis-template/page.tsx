"use client";

import { useCallback, useEffect, useState } from "react";
import Modal from "@/components/modal/Modal";
import DataDetailModal from "@/components/ui/DataDetailModal";
import IconButton from "@/components/ui/IconButton";
import PageHeader from "@/components/ui/PageHeader";
import FilterJumlahData from "@/components/filter/FilterJumlahData";
import { ActionButtonGroup, DataTableShell, EmptyTableRow, LoadingTableRow, Pagination, StatusBadge } from "@/components/ui/DataTable";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";
import FormJenisTemplate from "@/app/dashboard/jenis-template/FormJenisTemplate";
import type { JenisTemplate } from "@/types/jenisTemplate";
import { JenisTemplateService } from "@/services/jenisTemplate.service";
import Swal from "sweetalert2";
import { notifyError, notifySuccess } from "@/lib/error";
import { Eye, Layers3, Pencil, Plus, RefreshCcw, Trash2 } from "lucide-react";

export default function JenisTemplatePage() {
  const [data, setData] = useState<JenisTemplate[]>([]);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [loading, setLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [detailData, setDetailData] = useState<JenisTemplate | null>(null);
  const [editData, setEditData] = useState<JenisTemplate | null>(null);

  const totalPageSafe = totalPage || 1;

  useEffect(() => {
    const handler = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(handler);
  }, [search]);

  useEffect(() => { setPage(1); }, [debouncedSearch, limit]);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      const res = await JenisTemplateService.getAll({ page, limit, search: debouncedSearch });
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
  useDatabaseRealtime(() => { void fetchData(); }, { modules: ["jenis_template"] });

  const handleSubmit = async (form: any) => {
    try {
      if (editData) {
        await JenisTemplateService.update(editData.id, form);
      } else {
        await JenisTemplateService.create(form);
      }
      setOpen(false);
      setEditData(null);
      await fetchData();
      notifySuccess("Data jenis template berhasil disimpan");
    } catch (error) {
      notifyError(error, "Gagal menyimpan data jenis template");
    }
  };

  const handleDelete = async (id: number) => {
    const result = await Swal.fire({ title: "Yakin ingin hapus?", text: "Data tidak bisa dikembalikan!", icon: "warning", showCancelButton: true, confirmButtonColor: "#d33", cancelButtonColor: "#6b7280", confirmButtonText: "Ya, hapus!", cancelButtonText: "Batal" });
    if (!result.isConfirmed) return;
    try {
      await JenisTemplateService.delete(id);
      notifySuccess("Data jenis template berhasil dihapus");
      await fetchData();
    } catch (error) {
      notifyError(error, "Gagal menghapus data jenis template");
    }
  };

  return (
    <main className="premium-page space-y-6">
      <PageHeader
        title="Manajemen Jenis Template"
        subtitle="Kelola jenis template pesan agar kategori pesan lebih rapi dan mudah dipakai saat membuat reminder."
        eyebrow="Template Center"
        icon={<Layers3 size={14} />}
        actions={
          <div className="flex flex-wrap items-center gap-2">
          <IconButton label="Muat ulang" icon={<RefreshCcw size={17} className={loading ? "animate-spin" : ""} />} onClick={fetchData} disabled={loading} variant="secondary" />
          <IconButton label="Tambah jenis template" icon={<Plus size={18} />} onClick={() => { setEditData(null); setOpen(true); }} variant="primary" />
        </div>
        }
      />

      <DataTableShell
        title="Daftar Jenis Template"
        subtitle={`Total ${total.toLocaleString("id-ID")} data.`}
        toolbar={
          <div className="grid w-full grid-cols-1 gap-2 sm:grid-cols-[minmax(16rem,22rem)_auto]">
            <input suppressHydrationWarning placeholder="Cari nama..." value={search} onChange={(event) => setSearch(event.target.value)} className="input-premium" />
            <FilterJumlahData value={limit} onChange={setLimit} />
          </div>
        }
        footer={<Pagination page={page} totalPage={totalPageSafe} total={total} limit={limit} onChange={setPage} />}
      >
        <table className="datatable-table">
          <thead>
            <tr><th>No</th><th>Nama</th><th>Status</th><th>Created</th><th>Updated</th><th className="text-right">Aksi</th></tr>
          </thead>
          <tbody>
            {loading ? <LoadingTableRow colSpan={6} /> : data.length === 0 ? <EmptyTableRow colSpan={6} message="Tidak ada data" /> : data.map((item, index) => (
              <tr key={item.id}>
                <td className="font-black text-slate-800">{(page - 1) * limit + index + 1}</td>
                <td className="datatable-cell-wrap font-bold text-slate-950">{item.nama_template || "-"}</td>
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

      <DataDetailModal open={!!detailData} title="Detail Data" subtitle="Informasi lengkap dari baris tabel yang dipilih." raw={detailData} onClose={() => setDetailData(null)} />
      <Modal isOpen={open} onClose={() => { setOpen(false); setEditData(null); }}>
        <FormJenisTemplate onSubmit={handleSubmit} initialData={editData} />
      </Modal>
    </main>
  );
}

function formatDate(value?: string) {
  if (!value) return "-";
  return new Date(value).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}

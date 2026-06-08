"use client";

import FilterJumlahData from "@/components/filter/FilterJumlahData";
import Modal from "@/components/modal/Modal";
import DataDetailModal from "@/components/ui/DataDetailModal";
import IconButton from "@/components/ui/IconButton";
import PageHeader from "@/components/ui/PageHeader";
import FormAkun from "@/app/dashboard/petugas/FormAkun";
import FormPetugas from "@/app/dashboard/petugas/FormPetugas";
import { ActionButtonGroup, DataTableShell, EmptyTableRow, LoadingTableRow, Pagination, StatusBadge } from "@/components/ui/DataTable";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";
import { notifyError, notifySuccess } from "@/lib/error";
import { AkunService } from "@/services/akun.service";
import { PetugasService } from "@/services/petugas.service";
import { Petugas } from "@/types/petugas";
import { Eye, Pencil, Plus, RefreshCcw, Trash2, UserCog, Users } from "lucide-react";
import { useCallback, useEffect, useState } from "react";
import Swal from "sweetalert2";

export default function PetugasPage() {
  const [data, setData] = useState<Petugas[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [loading, setLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [detailData, setDetailData] = useState<any | null>(null);
  const [editData, setEditData] = useState<Petugas | null>(null);
  const [openAkun, setOpenAkun] = useState(false);
  const [selectedPetugas, setSelectedPetugas] = useState<Petugas | null>(null);
  const [akunData, setAkunData] = useState<any>(null);
  const [totalPage, setTotalPage] = useState(1);
  const totalPageSafe = Math.max(1, totalPage || 1);

  useEffect(() => {
    const handler = setTimeout(() => setDebouncedSearch(search), 300);
    return () => clearTimeout(handler);
  }, [search]);

  useEffect(() => { setPage(1); }, [debouncedSearch, limit]);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      const res = await PetugasService.getAll({ page, limit, search: debouncedSearch });
      setData(Array.isArray(res?.data) ? res.data : []);
      setTotal(res?.meta?.total ?? 0);
      setTotalPage(res?.meta?.total_page ?? res?.meta?.pages ?? 1);
    } catch (err) {
      console.error(err);
      setData([]);
      setTotal(0);
      setTotalPage(1);
    } finally {
      setLoading(false);
    }
  }, [page, limit, debouncedSearch]);

  useEffect(() => { void fetchData(); }, [fetchData]);
  const loadData = useCallback(async () => { await fetchData(); }, [fetchData]);

  const handleSubmit = async (form: any) => {
    try {
      if (editData) await PetugasService.update(editData.id, form);
      else await PetugasService.create(form);
      setOpen(false);
      setEditData(null);
      await fetchData();
      notifySuccess("Data petugas berhasil disimpan");
    } catch (error) {
      notifyError(error, "Gagal menyimpan data petugas");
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
      await PetugasService.delete(id);
      notifySuccess("Data petugas berhasil dihapus");
      await fetchData();
    } catch (error) {
      notifyError(error, "Gagal menghapus data petugas");
    }
  };

  const openModalAkun = async (item: Petugas) => {
    try {
      setSelectedPetugas(item);
      if (item.is_have_account) {
        const res = await AkunService.getByPetugas(item.id);
        setAkunData(res.data);
      } else {
        setAkunData(null);
      }
      setOpenAkun(true);
    } catch (error) {
      notifyError(error, "Gagal memuat akun petugas");
    }
  };

  const handleSubmitAkun = async (form: any) => {
    try {
      if (akunData?.id) await AkunService.update(akunData.id, form);
      else await AkunService.create({ ...form, id_petugas: selectedPetugas?.id });
      setOpenAkun(false);
      await fetchData();
      notifySuccess("Akun petugas berhasil disimpan");
    } catch (err: any) {
      notifyError(err, "Gagal menyimpan akun");
    }
  };

  useDatabaseRealtime(() => { void loadData(); }, { modules: ["petugas", "akun"] });

  return (
    <main className="premium-page dashboard-macbook-page space-y-6 p-0">
      <PageHeader
        title="Manajemen Petugas"
        subtitle="Kelola petugas, relasi instansi, akun login, status aktif, dan role dengan layout light-only MacBook style."
        eyebrow="Master Petugas"
        icon={<Users size={14} />}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <IconButton label="Muat ulang" icon={<RefreshCcw size={17} className={loading ? "animate-spin" : ""} />} onClick={loadData} disabled={loading} variant="secondary" />
            <IconButton label="Tambah petugas" icon={<Plus size={18} />} onClick={() => { setEditData(null); setOpen(true); }} variant="primary" />
          </div>
        }
      />

      <DataTableShell
        title="Daftar Petugas"
        subtitle={`Total ${total.toLocaleString("id-ID")} data petugas.`}
        toolbar={
          <div className="grid w-full grid-cols-1 gap-2 sm:grid-cols-[minmax(16rem,22rem)_auto]">
            <input suppressHydrationWarning placeholder="Cari nama, NIK, telepon, instansi..." value={search} onChange={(e) => setSearch(e.target.value)} className="input-premium" />
            <FilterJumlahData value={limit} onChange={setLimit} />
          </div>
        }
        footer={<Pagination page={page} totalPage={totalPageSafe} total={total} limit={limit} onChange={setPage} />}
      >
        <table className="datatable-table">
          <thead>
            <tr>
              <th>No</th>
              <th>Instansi</th>
              <th>Nama</th>
              <th>NIK</th>
              <th>Telepon</th>
              <th>Status</th>
              <th className="text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <LoadingTableRow colSpan={7} />
            ) : data.length === 0 ? (
              <EmptyTableRow colSpan={7} message="Tidak ada data petugas" />
            ) : (
              data.map((item, i) => (
                <tr key={item.id}>
                  <td className="font-black text-slate-800">{(page - 1) * limit + i + 1}</td>
                  <td className="datatable-cell-wrap font-semibold text-slate-900">{item.nama_instansi || item.instansi?.nama_instansi || "-"}</td>
                  <td className="datatable-cell-wrap font-bold text-slate-950">{item.nama_petugas || "-"}</td>
                  <td className="text-slate-700">{item.nik_petugas || "-"}</td>
                  <td className="text-slate-700">{item.telepon_petugas || "-"}</td>
                  <td><StatusBadge status={item.status_petugas} /></td>
                  <td className="text-right">
                    <ActionButtonGroup>
                      <IconButton label={item.is_have_account ? "Edit akun" : "Buat akun"} icon={<UserCog size={16} />} onClick={() => openModalAkun(item)} variant="success" />
                      <IconButton label="Detail petugas" icon={<Eye size={16} />} onClick={() => setDetailData(item)} variant="ghost" />
                      <IconButton label="Edit petugas" icon={<Pencil size={16} />} onClick={() => { setEditData(item); setOpen(true); }} variant="warning" />
                      <IconButton label="Hapus petugas" icon={<Trash2 size={16} />} onClick={() => handleDelete(item.id)} variant="danger" />
                    </ActionButtonGroup>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </DataTableShell>

      <DataDetailModal open={!!detailData} title="Detail Petugas" subtitle="Informasi lengkap dari baris tabel yang dipilih." raw={detailData} onClose={() => setDetailData(null)} />
      <Modal isOpen={open} onClose={() => { setOpen(false); setEditData(null); }}>
        <FormPetugas onSubmit={handleSubmit} initialData={editData} />
      </Modal>
      <Modal isOpen={openAkun} onClose={() => setOpenAkun(false)}>
        {selectedPetugas && <FormAkun id_petugas={selectedPetugas.id} instansi_id={selectedPetugas.instansi_id} initialData={akunData} onSubmit={handleSubmitAkun} />}
      </Modal>
    </main>
  );
}

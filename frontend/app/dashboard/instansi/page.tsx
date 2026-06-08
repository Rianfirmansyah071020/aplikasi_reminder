"use client";

import { useCallback, useEffect, useState } from "react";
import Modal from "@/components/modal/Modal";
import DataDetailModal from "@/components/ui/DataDetailModal";
import IconButton from "@/components/ui/IconButton";
import PageHeader from "@/components/ui/PageHeader";
import FormInstansi from "@/app/dashboard/instansi/FormInstansi";
import FilterJumlahData from "@/components/filter/FilterJumlahData";
import { ActionButtonGroup, DataTableShell, EmptyTableRow, LoadingTableRow, Pagination, StatusBadge } from "@/components/ui/DataTable";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";
import { InstansiService } from "@/services/instansi.service";
import type { Instansi } from "@/types/instansi";
import Swal from "sweetalert2";
import { notifyError, notifySuccess } from "@/lib/error";
import { Building2, Eye, MessageCircle, Pencil, Plus, RefreshCcw, Trash2 } from "lucide-react";

export default function InstansiPage() {
  const [data, setData] = useState<Instansi[]>([]);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [loading, setLoading] = useState(false);
  const [open, setOpen] = useState(false);
  const [detailData, setDetailData] = useState<Instansi | null>(null);
  const [editData, setEditData] = useState<Instansi | null>(null);
  const [testChatId, setTestChatId] = useState("");
  const [testingTelegramId, setTestingTelegramId] = useState<number | null>(null);

  const totalPageSafe = totalPage || 1;

  useEffect(() => {
    const handler = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(handler);
  }, [search]);

  useEffect(() => {
    setPage(1);
  }, [debouncedSearch, limit]);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      const res = await InstansiService.getAll({ page, limit, search: debouncedSearch });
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

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  useDatabaseRealtime(() => { void fetchData(); }, { modules: ["instansi"] });

  const handleSubmit = async (form: any) => {
    try {
      if (editData) {
        await InstansiService.update(editData.id, form);
      } else {
        await InstansiService.create(form);
      }
      setOpen(false);
      setEditData(null);
      await fetchData();
      notifySuccess("Data instansi berhasil disimpan");
    } catch (error) {
      notifyError(error, "Gagal menyimpan data instansi");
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
      await InstansiService.delete(id);
      notifySuccess("Data instansi berhasil dihapus");
      await fetchData();
    } catch (error) {
      notifyError(error, "Gagal menghapus data instansi");
    }
  };

  const handleTestTelegram = async (item: Instansi) => {
    const chatId = testChatId.trim();
    if (!chatId) {
      notifyError(new Error("Isi chat_id Telegram tujuan terlebih dahulu"), "Chat ID belum diisi");
      return;
    }
    try {
      setTestingTelegramId(item.id);
      await InstansiService.testTelegram(item.id, { chat_id: chatId });
      notifySuccess("Test Telegram berhasil dikirim");
    } catch (error) {
      notifyError(error, "Test Telegram gagal");
    } finally {
      setTestingTelegramId(null);
    }
  };

  return (
    <main className="premium-page space-y-6">
      <PageHeader
        title="Manajemen Instansi"
        subtitle="Kelola data instansi, token WhatsApp, token Telegram, status operasional, dan konfigurasi channel per tenant."
        eyebrow="Master Data"
        icon={<Building2 size={14} />}
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <IconButton label="Muat ulang" icon={<RefreshCcw size={17} className={loading ? "animate-spin" : ""} />} onClick={fetchData} disabled={loading} variant="secondary" />
            <IconButton label="Tambah instansi" icon={<Plus size={18} />} onClick={() => { setEditData(null); setOpen(true); }} variant="primary" />
          </div>
        }
      />

      <DataTableShell
        title="Daftar Instansi"
        subtitle={`Total ${total.toLocaleString("id-ID")} data instansi.`}
        toolbar={
          <div className="grid w-full grid-cols-1 gap-2 md:grid-cols-[minmax(16rem,22rem)_minmax(14rem,18rem)_auto]">
            <input suppressHydrationWarning placeholder="Cari nama, token, alamat, telepon..." value={search} onChange={(event) => setSearch(event.target.value)} className="input-premium" />
            <input suppressHydrationWarning placeholder="Chat ID Telegram untuk test" value={testChatId} onChange={(event) => setTestChatId(event.target.value)} className="input-premium" />
            <FilterJumlahData value={limit} onChange={setLimit} />
          </div>
        }
        footer={<Pagination page={page} totalPage={totalPageSafe} total={total} limit={limit} onChange={setPage} />}
      >
        <table className="datatable-table">
          <thead>
            <tr>
              <th>No</th>
              <th>Nama Instansi</th>
              <th>Token WA</th>
              <th>Token Telegram</th>
              <th>Alamat</th>
              <th>Telepon</th>
              <th>Status</th>
              <th>Created</th>
              <th>Updated</th>
              <th className="text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <LoadingTableRow colSpan={10} />
            ) : data.length === 0 ? (
              <EmptyTableRow colSpan={10} message="Tidak ada data instansi" />
            ) : (
              data.map((item, index) => (
                <tr key={item.id}>
                  <td className="font-black text-slate-800">{(page - 1) * limit + index + 1}</td>
                  <td className="datatable-cell-wrap font-bold text-slate-950">{item.nama_instansi || "-"}</td>
                  <td className="datatable-cell-wrap font-mono text-xs text-slate-600">{item.token_instansi || "-"}</td>
                  <td className="font-mono text-xs text-slate-600">{maskToken(item.token_telegram_bot)}</td>
                  <td className="datatable-cell-wrap text-slate-600">{item.alamat_instansi || "-"}</td>
                  <td>{item.telepon_instansi || "-"}</td>
                  <td><StatusBadge status={item.status} /></td>
                  <td className="whitespace-nowrap text-xs text-slate-500">{formatDate(item.created_at)}</td>
                  <td className="whitespace-nowrap text-xs text-slate-500">{formatDate(item.updated_at)}</td>
                  <td className="text-right">
                    <ActionButtonGroup>
                      <IconButton label="Detail instansi" icon={<Eye size={16} />} onClick={() => setDetailData(item)} variant="ghost" />
                      <IconButton label="Edit instansi" icon={<Pencil size={16} />} onClick={() => { setEditData(item); setOpen(true); }} variant="warning" />
                      <IconButton label={testingTelegramId === item.id ? "Mengirim test Telegram" : "Test Telegram"} icon={<MessageCircle size={16} className={testingTelegramId === item.id ? "animate-pulse" : ""} />} onClick={() => handleTestTelegram(item)} disabled={testingTelegramId === item.id} variant="success" />
                      <IconButton label="Hapus instansi" icon={<Trash2 size={16} />} onClick={() => handleDelete(item.id)} variant="danger" />
                    </ActionButtonGroup>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </DataTableShell>

      <DataDetailModal open={!!detailData} title="Detail Instansi" subtitle="Informasi lengkap dari baris tabel yang dipilih." raw={detailData} onClose={() => setDetailData(null)} />
      <Modal isOpen={open} onClose={() => { setOpen(false); setEditData(null); }}>
        <FormInstansi onSubmit={handleSubmit} initialData={editData} />
      </Modal>
    </main>
  );
}

function maskToken(value?: string) {
  if (!value) return "-";
  if (value.length <= 10) return "••••";
  return `${value.slice(0, 6)}••••${value.slice(-4)}`;
}

function formatDate(value?: string) {
  if (!value) return "-";
  return new Date(value).toLocaleString("id-ID", { dateStyle: "medium", timeStyle: "short" });
}

"use client";

import { useCallback, useEffect, useMemo, useState, type ReactNode } from "react";
import {
  ArrowDownAZ,
  CheckCircle2,
  ContactRound,
  Download,
  Eye,
  Filter,
  MessageCircle,
  Pencil,
  Plus,
  RefreshCw,
  RotateCcw,
  Search,
  Send,
  Trash2,
} from "lucide-react";
import Swal from "sweetalert2";

import Modal from "@/components/modal/Modal";
import DataDetailModal from "@/components/ui/DataDetailModal";
import FormContact from "@/app/dashboard/contacts/FormContact";
import PageHeader from "@/components/ui/PageHeader";
import IconButton from "@/components/ui/IconButton";
import { Contact, ContactForm } from "@/types/contact";
import { ContactService } from "@/services/contact.service";
import { getFieldErrorMap, notifyError, notifySuccess, type FieldErrorMap } from "@/lib/error";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";
import { OptionsService } from "@/services/options.service";
import { AccessService } from "@/services/access.service";
import { getRole, loadSession } from "@/lib/auth";
import type { OptionItem } from "@/types/api.type";
import {
  ActionButtonGroup,
  DataTableColumnHeader,
  DataTableEmptyState,
  DataTableFilter,
  DataTableLimit,
  DataTableLoading,
  DataTableSearch,
  DataTableShell,
  DataTableToolbar,
  EmptyTableRow,
  Pagination,
  StatusBadge,
} from "@/components/ui/DataTable";

type SortKey = "id" | "name" | "identifier" | "phone" | "chat_id" | "status" | "created_at" | "instansi_label";
type SortDir = "asc" | "desc";
type StatusFilter = "" | "1" | "0";
type Channel = "telegram" | "whatsapp";

const columnCount = 9;

export default function ContactPage() {
  const [data, setData] = useState<Contact[]>([]);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState<StatusFilter>("");
  const [sortBy, setSortBy] = useState<SortKey>("id");
  const [sortDir, setSortDir] = useState<SortDir>("desc");
  const [loading, setLoading] = useState(false);
  const [errorMessage, setErrorMessage] = useState("");
  const [open, setOpen] = useState(false);
  const [detailData, setDetailData] = useState<Contact | null>(null);
  const [editData, setEditData] = useState<Contact | null>(null);
  const [testing, setTesting] = useState<Record<string, boolean>>({});
  const [submitting, setSubmitting] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<FieldErrorMap>({});
  const [isSuperAdmin, setIsSuperAdmin] = useState(false);
  const [instansiOptions, setInstansiOptions] = useState<OptionItem[]>([]);
  const [permissions, setPermissions] = useState<string[]>([]);

  const totalPageSafe = Math.max(1, totalPage || 1);
  const activeCount = useMemo(() => data.filter((item) => item.status === 1).length, [data]);
  const telegramReadyCount = useMemo(() => data.filter((item) => Boolean(item.chat_id) && String(item.chat_id) !== "0").length, [data]);

  const canAccess = useCallback((permission: string) => {
    if (isSuperAdmin || permissions.includes("*")) return true;
    if (permissions.length === 0) return true;
    return permissions.includes(permission) || permissions.includes(permission.replace(/\.[^.]+$/, ".manage"));
  }, [isSuperAdmin, permissions]);

  useEffect(() => {
    const applySession = () => setIsSuperAdmin(getRole() === "super_admin");
    void loadSession().then(applySession);
    AccessService.me()
      .then((res) => {
        setPermissions(res.permissions ?? []);
        setIsSuperAdmin(res.level === "super_admin");
      })
      .catch(() => setPermissions([]));
  }, []);

  useEffect(() => {
    if (!isSuperAdmin) return;
    OptionsService.instansi({ active_only: true, selected_id: editData?.instansi_id ?? null })
      .then(setInstansiOptions)
      .catch(() => setInstansiOptions([]));
  }, [editData?.instansi_id, isSuperAdmin]);

  useEffect(() => {
    const handler = setTimeout(() => setDebouncedSearch(search.trim()), 350);
    return () => clearTimeout(handler);
  }, [search]);

  useEffect(() => {
    setPage(1);
  }, [debouncedSearch, statusFilter, limit]);

  const fetchData = useCallback(async () => {
    try {
      setLoading(true);
      setErrorMessage("");
      const res = await ContactService.getAll({
        page,
        limit,
        search: debouncedSearch,
        status: statusFilter,
        sort_by: sortBy,
        sort_dir: sortDir,
      });
      setData(Array.isArray(res.data) ? res.data : []);
      setTotal(Number(res.meta?.total ?? 0));
      setTotalPage(Number(res.meta?.pages ?? res.meta?.total_page ?? 1));
    } catch (error) {
      setData([]);
      setTotal(0);
      setTotalPage(1);
      setErrorMessage("Data contact gagal dimuat. Periksa koneksi API atau permission akun.");
      notifyError(error, "Gagal memuat data contact");
    } finally {
      setLoading(false);
    }
  }, [debouncedSearch, limit, page, sortBy, sortDir, statusFilter]);

  useEffect(() => {
    void fetchData();
  }, [fetchData]);

  useDatabaseRealtime(() => {
    void fetchData();
  }, { modules: ["contact", "contacts"] });

  const handleSort = (key: string) => {
    const nextKey = key as SortKey;
    setSortBy(nextKey);
    setSortDir((current) => (sortBy === nextKey && current === "asc" ? "desc" : "asc"));
    setPage(1);
  };

  const handleSubmit = async (form: ContactForm) => {
    try {
      setSubmitting(true);
      setFieldErrors({});
      if (editData) {
        await ContactService.update(editData.id, form);
        notifySuccess("Contact berhasil diperbarui");
      } else {
        await ContactService.create(form);
        notifySuccess("Contact berhasil ditambahkan");
      }
      setOpen(false);
      setEditData(null);
      await fetchData();
    } catch (error) {
      setFieldErrors(getFieldErrorMap(error));
      notifyError(error, "Gagal menyimpan contact");
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: number) => {
    const result = await Swal.fire({
      title: "Hapus contact?",
      text: "Contact akan dinonaktifkan dan tidak dipakai dalam proses aktif.",
      icon: "warning",
      showCancelButton: true,
      confirmButtonColor: "#dc2626",
      cancelButtonColor: "#64748b",
      confirmButtonText: "Ya, hapus",
      cancelButtonText: "Batal",
    });
    if (!result.isConfirmed) return;

    try {
      await ContactService.delete(id);
      notifySuccess("Contact berhasil dihapus");
      await fetchData();
    } catch (error) {
      notifyError(error, "Gagal menghapus contact");
    }
  };

  const handleTestChannel = async (contact: Contact, channel: Channel) => {
    const channelLabel = channel === "telegram" ? "Telegram" : "WhatsApp";
    const targetLabel = channel === "telegram" ? contact.chat_id || "-" : contact.phone || "-";

    if (contact.status !== 1) {
      notifyError(new Error("Contact nonaktif tidak dapat digunakan untuk test channel."), "Contact nonaktif");
      return;
    }
    if (channel === "telegram" && (!contact.chat_id || String(contact.chat_id) === "0")) {
      notifyError(new Error("Chat ID Telegram belum diisi."), "Target Telegram belum lengkap");
      return;
    }
    if (channel === "whatsapp" && !contact.phone) {
      notifyError(new Error("Nomor WhatsApp belum diisi."), "Target WhatsApp belum lengkap");
      return;
    }

    const confirm = await Swal.fire({
      title: `Test ${channelLabel}`,
      html: `<div style="text-align:left;font-size:13px;line-height:1.6"><b>Contact:</b> ${escapeHtml(contact.name)}<br/><b>Target:</b> ${escapeHtml(targetLabel)}<br/><span style="color:#64748b">Kosongkan pesan untuk memakai template test default.</span></div>`,
      input: "textarea",
      inputPlaceholder: `Pesan test ${channelLabel} opsional...`,
      inputAttributes: { maxlength: "1000" },
      showCancelButton: true,
      confirmButtonText: `Kirim Test ${channelLabel}`,
      cancelButtonText: "Batal",
      confirmButtonColor: channel === "telegram" ? "#2563eb" : "#16a34a",
      showLoaderOnConfirm: true,
      preConfirm: async (message) => {
        const key = `${channel}-${contact.id}`;
        try {
          setTesting((prev) => ({ ...prev, [key]: true }));
          return channel === "telegram"
            ? await ContactService.testTelegram(contact.id, String(message || ""))
            : await ContactService.testWhatsApp(contact.id, String(message || ""));
        } catch (error) {
          const err = error as Error;
          Swal.showValidationMessage(err.message || `Test ${channelLabel} gagal`);
          return false;
        } finally {
          setTesting((prev) => ({ ...prev, [key]: false }));
        }
      },
      allowOutsideClick: () => !Swal.isLoading(),
    });

    if (confirm.isConfirmed) {
      notifySuccess(`Test ${channelLabel} berhasil dikirim`);
      await Swal.fire({
        title: `Test ${channelLabel} berhasil`,
        text: "Provider mengembalikan respons sukses. Cek perangkat/akun tujuan untuk memastikan pesan diterima.",
        icon: "success",
        confirmButtonColor: "#2563eb",
      });
    }
  };

  const resetFilters = () => {
    setSearch("");
    setDebouncedSearch("");
    setStatusFilter("");
    setSortBy("id");
    setSortDir("desc");
    setPage(1);
  };

  const exportCurrentPage = () => {
    if (data.length === 0) {
      notifyError(new Error("Tidak ada data untuk diekspor."), "Export gagal");
      return;
    }
    const headers = ["No", "Nama", "Identifier", "Instansi", "WhatsApp", "Chat ID Telegram", "Status"];
    const rows = data.map((item, index) => [
      String((page - 1) * limit + index + 1),
      item.name,
      item.identifier,
      item.instansi_label || item.nama_instansi || "Instansi login",
      item.phone,
      item.chat_id && String(item.chat_id) !== "0" ? String(item.chat_id) : "-",
      item.status === 1 ? "Aktif" : "Nonaktif",
    ]);
    const csv = [headers, ...rows]
      .map((row) => row.map((value) => `"${String(value).replace(/"/g, '""')}"`).join(","))
      .join("\n");
    const blob = new Blob([`\uFEFF${csv}`], { type: "text/csv;charset=utf-8;" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `contacts-page-${page}.csv`;
    link.click();
    URL.revokeObjectURL(url);
    notifySuccess("Data halaman ini berhasil diekspor");
  };

  const openCreate = () => {
    setFieldErrors({});
    setEditData(null);
    setOpen(true);
  };

  const openEdit = (item: Contact) => {
    setFieldErrors({});
    setEditData(item);
    setOpen(true);
  };

  return (
    <main className="premium-page space-y-6 p-4 md:p-6">
      <PageHeader
        title="Manajemen Contact"
        subtitle="Kelola target WhatsApp dan Telegram dengan tabel responsive, filter, export, realtime refresh, dan test channel langsung dari baris data."
        actions={
          <>
            <IconButton label="Muat ulang data contact" icon={<RefreshCw size={17} className={loading ? "animate-spin" : ""} />} onClick={() => void fetchData()} disabled={loading} variant="secondary" />
            <IconButton label="Reset filter contact" icon={<RotateCcw size={17} />} onClick={resetFilters} variant="ghost" />
            <IconButton label="Export CSV halaman ini" icon={<Download size={17} />} onClick={exportCurrentPage} variant="secondary" />
            {canAccess("contacts.create") ? <IconButton label="Tambah contact" icon={<Plus size={17} />} onClick={openCreate} variant="primary" /> : null}
          </>
        }
      />

      <section className="grid grid-cols-1 gap-4 md:grid-cols-3">
        <MetricCard label="Total data" value={total} icon={<ContactRound size={18} />} />
        <MetricCard label="Aktif/page" value={activeCount} icon={<CheckCircle2 size={18} />} />
        <MetricCard label="Telegram/page" value={telegramReadyCount} icon={<Send size={18} />} />
      </section>

      <DataTableShell
        title="Daftar Contact"
        subtitle="Konten panjang otomatis turun ke bawah, lebar default cell mengikuti konfigurasi 200px, dan tabel tetap aman saat melebihi layar."
        toolbar={
          <DataTableToolbar>
            <div className="relative w-full sm:w-auto">
              <Search className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" size={16} />
              <DataTableSearch value={search} onChange={setSearch} placeholder="Cari nama, identifier, WA, chat ID..." />
            </div>
            <div className="flex w-full items-center gap-2 sm:w-auto">
              <Filter size={16} className="hidden text-slate-400 sm:block" />
              <DataTableFilter
                value={statusFilter}
                onChange={(value) => setStatusFilter(value as StatusFilter)}
                placeholder="Semua status"
                options={[
                  { label: "Aktif", value: "1" },
                  { label: "Nonaktif", value: "0" },
                ]}
              />
            </div>
            <DataTableLimit value={limit} onChange={setLimit} />
          </DataTableToolbar>
        }
        footer={<Pagination page={page} totalPage={totalPageSafe} total={total} limit={limit} onChange={setPage} />}
      >
        <table className="datatable-table datatable-bootstrap">
          <thead>
            <tr>
              <th className="w-20">No</th>
              <th className="min-w-[220px]"><DataTableColumnHeader label="Nama" sortKey="name" sortBy={sortBy} sortDir={sortDir} onSort={handleSort} /></th>
              <th className="min-w-[180px]"><DataTableColumnHeader label="Identifier" sortKey="identifier" sortBy={sortBy} sortDir={sortDir} onSort={handleSort} /></th>
              <th className="min-w-[180px]"><DataTableColumnHeader label="Instansi" sortKey="instansi_label" sortBy={sortBy} sortDir={sortDir} onSort={handleSort} /></th>
              <th className="min-w-[170px]"><DataTableColumnHeader label="WhatsApp" sortKey="phone" sortBy={sortBy} sortDir={sortDir} onSort={handleSort} /></th>
              <th className="min-w-[220px]"><DataTableColumnHeader label="Chat ID Telegram" sortKey="chat_id" sortBy={sortBy} sortDir={sortDir} onSort={handleSort} /></th>
              <th className="min-w-[120px]"><DataTableColumnHeader label="Status" sortKey="status" sortBy={sortBy} sortDir={sortDir} onSort={handleSort} /></th>
              <th className="min-w-[130px] text-center">Test</th>
              <th className="min-w-[150px] text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <DataTableLoading colSpan={columnCount} message="Memuat data contact..." />
            ) : errorMessage ? (
              <tr>
                <td colSpan={columnCount} className="px-4 py-10">
                  <DataTableEmptyState title="Data gagal dimuat" description={errorMessage} />
                </td>
              </tr>
            ) : data.length === 0 ? (
              <EmptyTableRow colSpan={columnCount} message="Belum ada contact sesuai filter." />
            ) : (
              data.map((item, index) => {
                const rowNumber = (page - 1) * limit + index + 1;
                const telegramReady = Boolean(item.chat_id) && String(item.chat_id) !== "0" && item.status === 1;
                const waReady = Boolean(item.phone) && item.status === 1;
                const telegramKey = `telegram-${item.id}`;
                const waKey = `whatsapp-${item.id}`;

                return (
                  <tr key={item.id}>
                    <td className="font-black text-slate-700">#{rowNumber}</td>
                    <td className="datatable-cell-wrap">
                      <div className="flex min-w-0 items-start gap-3">
                        <div className="mt-0.5 flex h-9 w-9 shrink-0 items-center justify-center rounded-2xl bg-blue-50 text-blue-600">
                          <ContactRound size={17} />
                        </div>
                        <div className="min-w-0">
                          <p className="font-black text-slate-900">{item.name}</p>
                          <p className="mt-1 text-xs text-slate-500">{item.status === 1 ? "Siap digunakan" : "Nonaktif"}</p>
                        </div>
                      </div>
                    </td>
                    <td className="datatable-cell-wrap font-semibold text-slate-700">{item.identifier}</td>
                    <td className="datatable-cell-wrap text-slate-600">{item.instansi_label || item.nama_instansi || "Instansi login"}</td>
                    <td className="datatable-cell-wrap">{item.phone || "-"}</td>
                    <td className="datatable-cell-wrap">{item.chat_id && String(item.chat_id) !== "0" ? item.chat_id : <span className="text-slate-400">Belum diisi</span>}</td>
                    <td><StatusBadge status={item.status} /></td>
                    <td>
                      <div className="flex flex-nowrap justify-center gap-2">
                        {canAccess("contacts.update") ? (
                          <>
                            <IconButton
                              label={telegramReady ? "Kirim test Telegram" : "Chat ID Telegram belum lengkap atau contact nonaktif"}
                              icon={<Send size={15} />}
                              disabled={!telegramReady || Boolean(testing[telegramKey])}
                              onClick={() => void handleTestChannel(item, "telegram")}
                              variant="primary"
                            />
                            <IconButton
                              label={waReady ? "Kirim test WhatsApp" : "Nomor WhatsApp belum lengkap atau contact nonaktif"}
                              icon={<MessageCircle size={15} />}
                              disabled={!waReady || Boolean(testing[waKey])}
                              onClick={() => void handleTestChannel(item, "whatsapp")}
                              variant="success"
                            />
                          </>
                        ) : (
                          <span className="text-xs font-semibold text-slate-400">Tidak ada akses</span>
                        )}
                      </div>
                    </td>
                    <td>
                      <ActionButtonGroup>
                        <IconButton label="Lihat detail contact" icon={<Eye size={15} />} onClick={() => setDetailData(item)} variant="ghost" />
                        {canAccess("contacts.update") ? <IconButton label="Edit contact" icon={<Pencil size={15} />} onClick={() => openEdit(item)} variant="warning" /> : null}
                        {canAccess("contacts.delete") ? <IconButton label="Hapus contact" icon={<Trash2 size={15} />} onClick={() => void handleDelete(item.id)} variant="danger" /> : null}
                      </ActionButtonGroup>
                    </td>
                  </tr>
                );
              })
            )}
          </tbody>
        </table>
      </DataTableShell>

      <div className="grid gap-3 md:grid-cols-3">
        <InfoCard icon={<Send size={18} />} title="Test Telegram" description="Menggunakan Chat ID pada contact dan token bot milik instansi login." />
        <InfoCard icon={<MessageCircle size={18} />} title="Test WhatsApp" description="Menggunakan nomor contact dan konfigurasi provider WhatsApp backend." />
        <InfoCard icon={<ArrowDownAZ size={18} />} title="Tabel responsive" description="Search, filter, sort, pagination, export, scroll horizontal, dan wrapping 200px sudah aktif." />
      </div>

      <DataDetailModal
        open={Boolean(detailData)}
        title="Detail Contact"
        subtitle="Informasi lengkap contact untuk audit operasional."
        raw={detailData as unknown as Record<string, unknown> | null}
        onClose={() => setDetailData(null)}
      />

      <Modal
        isOpen={open}
        title={editData ? "Edit Contact" : "Tambah Contact"}
        description="Form contact sudah light-only, responsive, memakai label instansi, dan validasi inline."
        onClose={() => {
          if (submitting) return;
          setOpen(false);
          setEditData(null);
          setFieldErrors({});
        }}
      >
        <FormContact
          onSubmit={handleSubmit}
          initialData={editData}
          submitting={submitting}
          fieldErrors={fieldErrors}
          isSuperAdmin={isSuperAdmin}
          instansiOptions={instansiOptions}
        />
      </Modal>
    </main>
  );
}

function MetricCard({ label, value, icon }: { label: string; value: number; icon: ReactNode }) {
  return (
    <div className="macbook-card rounded-3xl p-4 text-center">
      <div className="mx-auto mb-2 flex h-10 w-10 items-center justify-center rounded-2xl bg-blue-50 text-blue-600">{icon}</div>
      <p className="text-2xl font-black text-slate-950">{value.toLocaleString("id-ID")}</p>
      <p className="mt-1 text-xs font-bold uppercase tracking-widest text-slate-400">{label}</p>
    </div>
  );
}

function InfoCard({ icon, title, description }: { icon: ReactNode; title: string; description: string }) {
  return (
    <div className="macbook-card rounded-3xl p-4">
      <div className="mb-3 flex h-10 w-10 items-center justify-center rounded-2xl bg-blue-50 text-blue-600">{icon}</div>
      <h3 className="font-black text-slate-900">{title}</h3>
      <p className="mt-2 text-sm leading-6 text-slate-500">{description}</p>
    </div>
  );
}

function escapeHtml(value: string) {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/\"/g, "&quot;")
    .replace(/'/g, "&#039;");
}

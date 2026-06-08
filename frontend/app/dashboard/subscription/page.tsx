"use client";

import { useCallback, useEffect, useState } from "react";
import { SubscriptionService } from "@/services/subscription.service";
import SearchableSelect from "@/components/ui/SearchableSelect";
import PageHeader from "@/components/ui/PageHeader";
import IconButton from "@/components/ui/IconButton";
import HydrationSafeInput from "@/components/ui/HydrationSafeInput";
import { InstansiService } from "@/services/instansi.service";
import { Instansi } from "@/types/instansi";
import { InstansiSubscription, SubscriptionOverview, SubscriptionPayment, SubscriptionPlan } from "@/types/subscription";
import Swal from "sweetalert2";
import FilterJumlahData from "@/components/filter/FilterJumlahData";
import { DataTableShell, EmptyTableRow, LoadingTableRow, Pagination } from "@/components/ui/DataTable";
import { CheckCircle2, Eye, MessageCircle, Pencil, RefreshCcw, Save, Trash2, XCircle } from "lucide-react";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";

const rupiah = new Intl.NumberFormat("id-ID", {
  style: "currency",
  currency: "IDR",
  maximumFractionDigits: 0,
});

type PlanForm = {
  code: string;
  name: string;
  description: string;
  price_monthly: string;
  price_yearly: string;
  max_contacts: string;
  max_petugas: string;
  max_reminders_per_month: string;
  max_messages_per_day: string;
  max_whatsapp_messages_per_month: string;
  max_telegram_messages_per_month: string;
  can_use_whatsapp: boolean;
  can_use_telegram: boolean;
  can_use_api: boolean;
  status: number;
};

type AssignForm = {
  id?: number;
  instansi_id: string;
  plan_id: string;
  status: string;
  start_at: string;
  end_at: string;
  trial_end_at: string;
  notes: string;
};

const emptyPlanForm: PlanForm = {
  code: "",
  name: "",
  description: "",
  price_monthly: "0",
  price_yearly: "0",
  max_contacts: "0",
  max_petugas: "0",
  max_reminders_per_month: "0",
  max_messages_per_day: "0",
  max_whatsapp_messages_per_month: "0",
  max_telegram_messages_per_month: "0",
  can_use_whatsapp: true,
  can_use_telegram: false,
  can_use_api: false,
  status: 1,
};

const emptyAssignForm: AssignForm = {
  instansi_id: "",
  plan_id: "",
  status: "active",
  start_at: new Date().toISOString().slice(0, 10),
  end_at: "",
  trial_end_at: "",
  notes: "",
};

export default function SubscriptionPage() {
  const [plans, setPlans] = useState<SubscriptionPlan[]>([]);
  const [subscriptions, setSubscriptions] = useState<InstansiSubscription[]>([]);
  const [payments, setPayments] = useState<SubscriptionPayment[]>([]);
  const [overview, setOverview] = useState<SubscriptionOverview | null>(null);
  const [waChatUrl, setWaChatUrl] = useState("");
  const [loading, setLoading] = useState(true);
  const [planSearch, setPlanSearch] = useState("");
  const [subscriptionSearch, setSubscriptionSearch] = useState("");
  const [paymentSearch, setPaymentSearch] = useState("");
  const [planPage, setPlanPage] = useState(1);
  const [planLimit, setPlanLimit] = useState(10);
  const [planTotal, setPlanTotal] = useState(0);
  const [planTotalPage, setPlanTotalPage] = useState(1);
  const [subscriptionPage, setSubscriptionPage] = useState(1);
  const [subscriptionLimit, setSubscriptionLimit] = useState(10);
  const [subscriptionTotal, setSubscriptionTotal] = useState(0);
  const [subscriptionTotalPage, setSubscriptionTotalPage] = useState(1);
  const [paymentPage, setPaymentPage] = useState(1);
  const [paymentLimit, setPaymentLimit] = useState(10);
  const [paymentTotal, setPaymentTotal] = useState(0);
  const [paymentTotalPage, setPaymentTotalPage] = useState(1);
  const [planForm, setPlanForm] = useState<PlanForm>(emptyPlanForm);
  const [assignForm, setAssignForm] = useState<AssignForm>(emptyAssignForm);
  const [instansiOptions, setInstansiOptions] = useState<Instansi[]>([]);

  const loadData = useCallback(async () => {
    try {
      setLoading(true);
      const [planRes, subRes, paymentRes, instansiRes] = await Promise.all([
        SubscriptionService.plans({ page: planPage, limit: planLimit, search: planSearch }),
        SubscriptionService.subscriptions({ page: subscriptionPage, limit: subscriptionLimit, search: subscriptionSearch }).catch(() => ({ data: [], meta: { total: 0, pages: 1, total_page: 1 } })),
        SubscriptionService.payments({ page: paymentPage, limit: paymentLimit, search: paymentSearch }).catch(() => ({ data: [], meta: { total: 0, pages: 1, total_page: 1 } })),
        InstansiService.getAll({ page: 1, limit: 100, search: "" }).catch(() => ({ data: [] })),
      ]);
      setPlans((planRes.data ?? []) as SubscriptionPlan[]);
      setPlanTotal(planRes.meta?.total ?? 0);
      setPlanTotalPage(planRes.meta?.total_page ?? planRes.meta?.pages ?? 1);
      setSubscriptions((subRes.data ?? []) as InstansiSubscription[]);
      setSubscriptionTotal(subRes.meta?.total ?? 0);
      setSubscriptionTotalPage(subRes.meta?.total_page ?? subRes.meta?.pages ?? 1);
      setPayments((paymentRes.data ?? []) as SubscriptionPayment[]);
      setPaymentTotal(paymentRes.meta?.total ?? 0);
      setPaymentTotalPage(paymentRes.meta?.total_page ?? paymentRes.meta?.pages ?? 1);
      setInstansiOptions((instansiRes.data ?? []) as Instansi[]);

      try {
        setOverview(await SubscriptionService.active());
      } catch {
        setOverview(null);
      }

      try {
        const chat = await SubscriptionService.chatWhatsapp();
        setWaChatUrl(chat.url);
      } catch {
        setWaChatUrl("");
      }
    } catch (error) {
      console.error(error);
      Swal.fire("Gagal", "Gagal memuat data langganan", "error");
    } finally {
      setLoading(false);
    }
  }, [planPage, planLimit, planSearch, subscriptionPage, subscriptionLimit, subscriptionSearch, paymentPage, paymentLimit, paymentSearch]);

  useEffect(() => {
    const timer = window.setTimeout(loadData, 300);
    return () => window.clearTimeout(timer);
  }, [loadData]);

  useDatabaseRealtime(() => loadData(), { modules: ["subscription"] });

  useEffect(() => { setPlanPage(1); }, [planSearch, planLimit]);
  useEffect(() => { setSubscriptionPage(1); }, [subscriptionSearch, subscriptionLimit]);
  useEffect(() => { setPaymentPage(1); }, [paymentSearch, paymentLimit]);

  const savePlan = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!planForm.code.trim() || !planForm.name.trim()) {
      Swal.fire("Lengkapi data", "Kode dan nama plan wajib diisi", "warning");
      return;
    }
    const payload = {
      code: planForm.code.trim(),
      name: planForm.name.trim(),
      description: planForm.description,
      price_monthly: Number(planForm.price_monthly || 0),
      price_yearly: Number(planForm.price_yearly || 0),
      max_contacts: Number(planForm.max_contacts || 0),
      max_petugas: Number(planForm.max_petugas || 0),
      max_reminders_per_month: Number(planForm.max_reminders_per_month || 0),
      max_messages_per_day: Number(planForm.max_messages_per_day || 0),
      max_whatsapp_messages_per_month: Number(planForm.max_whatsapp_messages_per_month || 0),
      max_telegram_messages_per_month: Number(planForm.max_telegram_messages_per_month || 0),
      can_use_whatsapp: planForm.can_use_whatsapp,
      can_use_telegram: planForm.can_use_telegram,
      can_use_api: planForm.can_use_api,
      status: planForm.status,
    };

    try {
      if ((planForm as PlanForm & { id?: number }).id) {
        await SubscriptionService.updatePlan((planForm as PlanForm & { id: number }).id, payload);
      } else {
        await SubscriptionService.createPlan(payload);
      }
      setPlanForm(emptyPlanForm);
      await loadData();
      Swal.fire("Berhasil", "Plan berhasil disimpan", "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal menyimpan plan";
      Swal.fire("Gagal", message, "error");
    }
  };

  const editPlan = (plan: SubscriptionPlan) => {
    setPlanForm({
      ...(emptyPlanForm as PlanForm),
      ...(plan as unknown as PlanForm),
      price_monthly: String(plan.price_monthly),
      price_yearly: String(plan.price_yearly),
      max_contacts: String(plan.max_contacts),
      max_petugas: String(plan.max_petugas),
      max_reminders_per_month: String(plan.max_reminders_per_month),
      max_messages_per_day: String(plan.max_messages_per_day),
      max_whatsapp_messages_per_month: String(plan.max_whatsapp_messages_per_month),
      max_telegram_messages_per_month: String(plan.max_telegram_messages_per_month),
      status: plan.status,
      id: plan.id,
    } as PlanForm & { id: number });
  };

  const deletePlan = async (id: number) => {
    const confirm = await Swal.fire({ title: "Nonaktifkan plan?", text: "Plan akan diberi status tidak aktif.", icon: "warning", showCancelButton: true, confirmButtonText: "Ya", cancelButtonText: "Batal" });
    if (!confirm.isConfirmed) return;
    try {
      await SubscriptionService.deletePlan(id);
      await loadData();
      Swal.fire("Berhasil", "Plan dinonaktifkan", "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal menonaktifkan plan";
      Swal.fire("Gagal", message, "error");
    }
  };

  const saveSubscription = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!assignForm.plan_id || (!assignForm.id && !assignForm.instansi_id)) {
      Swal.fire("Lengkapi data", "Instansi dan plan wajib diisi", "warning");
      return;
    }

    const payload = {
      instansi_id: Number(assignForm.instansi_id),
      plan_id: Number(assignForm.plan_id),
      status: assignForm.status,
      start_at: assignForm.start_at || undefined,
      end_at: assignForm.end_at || undefined,
      trial_end_at: assignForm.trial_end_at || undefined,
      notes: assignForm.notes,
    };

    try {
      if (assignForm.id) {
        await SubscriptionService.updateSubscription(assignForm.id, payload);
      } else {
        await SubscriptionService.assign(payload);
      }
      setAssignForm(emptyAssignForm);
      await loadData();
      Swal.fire("Berhasil", "Langganan berhasil disimpan", "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal menyimpan langganan";
      Swal.fire("Gagal", message, "error");
    }
  };

  const editSubscription = (item: InstansiSubscription) => {
    setAssignForm({
      id: item.id,
      instansi_id: String(item.instansi_id),
      plan_id: String(item.plan_id),
      status: item.status,
      start_at: dateInput(item.start_at),
      end_at: item.end_at ? dateInput(item.end_at) : "",
      trial_end_at: item.trial_end_at ? dateInput(item.trial_end_at) : "",
      notes: item.notes || "",
    });
  };

  const deleteSubscription = async (id: number) => {
    const confirm = await Swal.fire({ title: "Batalkan langganan?", text: "Status subscription akan menjadi cancelled.", icon: "warning", showCancelButton: true, confirmButtonText: "Ya", cancelButtonText: "Batal" });
    if (!confirm.isConfirmed) return;
    try {
      await SubscriptionService.deleteSubscription(id);
      await loadData();
      Swal.fire("Berhasil", "Langganan dibatalkan", "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal membatalkan langganan";
      Swal.fire("Gagal", message, "error");
    }
  };

  const showSubscriptionDetail = (item: InstansiSubscription) => {
    Swal.fire({
      title: `Detail ${item.nama_instansi || item.instansi_id}`,
      html: `<div style="text-align:left;font-size:14px;line-height:1.7">
        <b>Plan:</b> ${item.plan_name || item.plan_id}<br/>
        <b>Status:</b> ${item.status}<br/>
        <b>Mulai:</b> ${formatDate(item.start_at)}<br/>
        <b>Berakhir:</b> ${item.end_at ? formatDate(item.end_at) : "-"}<br/>
        <b>Masa tenggang:</b> ${item.payment_grace_until ? formatDate(item.payment_grace_until) : "-"}<br/>
        <b>Akses:</b> ${item.is_access_allowed ? "Diizinkan" : "Ditolak"}<br/>
        <b>Alasan blokir:</b> ${item.access_block_reason || "-"}<br/>
        <b>Contact:</b> ${item.contacts_count ?? 0}<br/>
        <b>Petugas:</b> ${item.petugas_count ?? 0}<br/>
        <b>Reminder bulan ini:</b> ${item.reminders_created ?? 0}<br/>
        <b>Catatan:</b> ${item.notes || "-"}
      </div>`,
      confirmButtonText: "Tutup",
    });
  };

  const uploadProof = async (subscriptionId: number, file?: File | null) => {
    if (!file) return;
    const formData = new FormData();
    formData.append("proof", file);
    formData.append("payment_method", "transfer");
    try {
      await SubscriptionService.uploadPaymentProof(subscriptionId, formData);
      await loadData();
      Swal.fire("Berhasil", "Bukti pembayaran berhasil diupload", "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal upload bukti pembayaran";
      Swal.fire("Gagal", message, "error");
    }
  };

  const verifyPayment = async (id: number, status: "verified" | "rejected") => {
    try {
      await SubscriptionService.verifyPayment(id, { payment_status: status });
      await loadData();
      Swal.fire("Berhasil", `Pembayaran ${status}`, "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal update pembayaran";
      Swal.fire("Gagal", message, "error");
    }
  };

  const waQuota = overview?.quotas?.whatsapp;
  const tgQuota = overview?.quotas?.telegram;

  return (
    <main className="premium-page space-y-6">
      <PageHeader
        title="Langganan"
        subtitle="Kelola plan, masa aktif, bukti pembayaran, quota WA/Telegram bulanan, dan akses instansi."
        actions={
          <>
            {waChatUrl ? (
              <a href={waChatUrl} target="_blank" className="icon-button icon-button-success" title="Chat WhatsApp aplikasi" aria-label="Chat WhatsApp aplikasi">
                <MessageCircle size={17} />
                <span className="sr-only">Chat WhatsApp aplikasi</span>
                <span className="icon-button-tooltip" role="tooltip">Chat WhatsApp aplikasi</span>
              </a>
            ) : null}
            <IconButton label="Muat ulang langganan" icon={<RefreshCcw size={17} className={loading ? "animate-spin" : ""} />} onClick={loadData} disabled={loading} variant="secondary" />
          </>
        }
      />

      <section className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4">
        <SummaryCard label="Plan Aktif" value={overview?.plan?.name || "Belum aktif"} sub={overview?.subscription?.status || "-"} />
        <SummaryCard label="Masa Aktif" value={overview?.subscription?.end_at ? formatDate(overview.subscription.end_at) : "Unlimited"} sub={`Grace ${overview?.billing?.grace_days ?? 0} hari`} />
        <SummaryCard label="WA Bulanan" value={quotaText(waQuota?.used ?? 0, waQuota?.limit ?? 0)} sub={`Sisa ${remainText(waQuota?.remain ?? -1)}`} />
        <SummaryCard label="Telegram Bulanan" value={quotaText(tgQuota?.used ?? 0, tgQuota?.limit ?? 0)} sub={`Sisa ${remainText(tgQuota?.remain ?? -1)}`} />
      </section>

      <section className="grid grid-cols-1 xl:grid-cols-3 gap-4">
        <form onSubmit={savePlan} className="premium-card rounded-[1.5rem] p-5 space-y-4">
          <div className="flex items-start justify-between gap-3">
            <div>
              <h2 className="text-lg font-black text-slate-950">CRUD Plan</h2>
              <p className="text-xs font-medium text-slate-500">Limit 0 berarti unlimited.</p>
            </div>
            <IconButton type="button" label="Reset form plan" icon={<RefreshCcw size={16} />} onClick={() => setPlanForm(emptyPlanForm)} variant="ghost" />
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
            <Input label="Kode" value={planForm.code} onChange={(v) => setPlanForm((p) => ({ ...p, code: v }))} />
            <Input label="Nama" value={planForm.name} onChange={(v) => setPlanForm((p) => ({ ...p, name: v }))} />
            <Input label="Harga Bulanan" type="number" value={planForm.price_monthly} onChange={(v) => setPlanForm((p) => ({ ...p, price_monthly: v }))} />
            <Input label="Harga Tahunan" type="number" value={planForm.price_yearly} onChange={(v) => setPlanForm((p) => ({ ...p, price_yearly: v }))} />
            <Input label="Max Contact" type="number" value={planForm.max_contacts} onChange={(v) => setPlanForm((p) => ({ ...p, max_contacts: v }))} />
            <Input label="Max Petugas" type="number" value={planForm.max_petugas} onChange={(v) => setPlanForm((p) => ({ ...p, max_petugas: v }))} />
            <Input label="Max Reminder/Bulan" type="number" value={planForm.max_reminders_per_month} onChange={(v) => setPlanForm((p) => ({ ...p, max_reminders_per_month: v }))} />
            <Input label="Max Pesan/Hari" type="number" value={planForm.max_messages_per_day} onChange={(v) => setPlanForm((p) => ({ ...p, max_messages_per_day: v }))} />
            <Input label="Max WA/Bulan" type="number" value={planForm.max_whatsapp_messages_per_month} onChange={(v) => setPlanForm((p) => ({ ...p, max_whatsapp_messages_per_month: v }))} />
            <Input label="Max Telegram/Bulan" type="number" value={planForm.max_telegram_messages_per_month} onChange={(v) => setPlanForm((p) => ({ ...p, max_telegram_messages_per_month: v }))} />
          </div>
          <textarea value={planForm.description} onChange={(e) => setPlanForm((p) => ({ ...p, description: e.target.value }))} placeholder="Deskripsi" className="premium-input" rows={2} />
          <div className="flex flex-wrap gap-3 text-sm">
            <Check label="WhatsApp" checked={planForm.can_use_whatsapp} onChange={(v) => setPlanForm((p) => ({ ...p, can_use_whatsapp: v }))} />
            <Check label="Telegram" checked={planForm.can_use_telegram} onChange={(v) => setPlanForm((p) => ({ ...p, can_use_telegram: v }))} />
            <Check label="API" checked={planForm.can_use_api} onChange={(v) => setPlanForm((p) => ({ ...p, can_use_api: v }))} />
          </div>
          <SearchableSelect
            label="Status Plan"
            value={planForm.status}
            onChange={(value) => setPlanForm((p) => ({ ...p, status: Number(value || 0) }))}
            options={[
              { value: 1, label: "Aktif", description: "Plan tampil di halaman berlangganan dan bisa dipilih user." },
              { value: 0, label: "Nonaktif", description: "Plan disembunyikan dari pilihan baru." },
            ]}
            placeholder="Pilih status plan"
            searchPlaceholder="Cari status..."
            allowClear={false}
          />
          <div className="flex justify-end border-t border-slate-100 pt-4"><IconButton type="submit" label="Simpan plan" icon={<Save size={18} />} variant="primary" /></div>
        </form>

        <div className="xl:col-span-2">
          <DataTableShell
            title="Daftar Plan"
            subtitle="Harga, fitur, dan quota setiap paket ditampilkan dalam table responsive dengan pencarian live."
            toolbar={
              <div className="flex flex-col gap-2 sm:flex-row">
                <input value={planSearch} onChange={(e) => setPlanSearch(e.target.value)} placeholder="Cari plan..." className="input-premium w-full sm:w-64" />
                <FilterJumlahData value={planLimit} onChange={setPlanLimit} />
              </div>
            }
            footer={<Pagination page={planPage} totalPage={planTotalPage} total={planTotal} limit={planLimit} onChange={setPlanPage} />}
          >
            <table>
              <thead>
                <tr>
                  <th>Kode</th>
                  <th>Nama</th>
                  <th>Harga</th>
                  <th>Limit</th>
                  <th>Fitur</th>
                  <th>Status</th>
                  <th className="text-right">Aksi</th>
                </tr>
              </thead>
              <tbody>
                {loading ? (
                  <LoadingTableRow colSpan={7} />
                ) : plans.length === 0 ? (
                  <EmptyTableRow colSpan={7} message="Belum ada plan" />
                ) : (
                  plans.map((plan) => (
                    <tr key={plan.id}>
                      <td className="font-mono text-xs font-bold uppercase text-slate-900">{plan.code}</td>
                      <td className="datatable-cell-wrap">
                        <p className="font-bold text-slate-900">{plan.name}</p>
                        <p className="text-xs text-slate-500 line-clamp-2">{plan.description || "-"}</p>
                      </td>
                      <td>
                        <p className="font-bold text-blue-700">{rupiah.format(plan.price_monthly)} / bulan</p>
                        <p className="text-xs text-slate-500">{rupiah.format(plan.price_yearly)} / tahun</p>
                      </td>
                      <td className="datatable-cell-wrap text-xs">
                        <p>Contact: <b>{limitLabel(plan.max_contacts)}</b></p>
                        <p>Petugas: <b>{limitLabel(plan.max_petugas)}</b></p>
                        <p>Reminder: <b>{limitLabel(plan.max_reminders_per_month)}</b></p>
                        <p>WA/TG: <b>{limitLabel(plan.max_whatsapp_messages_per_month)}</b> / <b>{limitLabel(plan.max_telegram_messages_per_month)}</b></p>
                      </td>
                      <td>
                        <div className="flex flex-wrap gap-1 text-xs">
                          <Badge active={plan.can_use_whatsapp}>WhatsApp</Badge>
                          <Badge active={plan.can_use_telegram}>Telegram</Badge>
                          <Badge active={plan.can_use_api}>API</Badge>
                        </div>
                      </td>
                      <td><span className={`rounded-full px-3 py-1 text-xs font-bold ${plan.status === 1 ? "bg-green-50 text-green-700" : "bg-gray-100 text-gray-500"}`}>{plan.status === 1 ? "Aktif" : "Nonaktif"}</span></td>
                      <td className="text-right">
                        <div className="flex flex-wrap justify-end gap-1">
                          <IconButton label="Edit plan" icon={<Pencil size={16} />} onClick={() => editPlan(plan)} variant="warning" />
                          <IconButton label="Nonaktifkan plan" icon={<XCircle size={16} />} onClick={() => deletePlan(plan.id)} variant="danger" />
                        </div>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </DataTableShell>
        </div>
      </section>

      <section className="grid grid-cols-1 xl:grid-cols-3 gap-4">
        <form onSubmit={saveSubscription} className="premium-card rounded-[1.5rem] p-5 space-y-4">
          <div className="flex items-start justify-between gap-3">
            <div>
              <h2 className="text-lg font-black text-slate-950">Assign / Edit Langganan</h2>
              <p className="text-xs font-medium text-slate-500">Masa aktif dan status dipakai middleware untuk menolak akses bila expired.</p>
            </div>
            <IconButton type="button" label="Reset form langganan" icon={<RefreshCcw size={16} />} onClick={() => setAssignForm(emptyAssignForm)} variant="ghost" />
          </div>
          <SearchableSelect
            label="Instansi"
            helperText={assignForm.id ? "Instansi tidak dapat diubah saat edit subscription." : "Cari nama, alamat, atau nomor telepon instansi."}
            value={assignForm.instansi_id}
            disabled={Boolean(assignForm.id)}
            onChange={(value) => setAssignForm((prev) => ({ ...prev, instansi_id: String(value) }))}
            options={instansiOptions.map((instansi) => ({
              value: instansi.id,
              label: instansi.nama_instansi,
              description: `${instansi.alamat_instansi || "Tanpa alamat"} · ${instansi.telepon_instansi || "Tanpa telepon"}`,
            }))}
            placeholder="Cari dan pilih instansi"
            searchPlaceholder="Cari instansi..."
            emptyText="Instansi tidak ditemukan"
          />
          <SearchableSelect
            label="Plan Langganan"
            value={assignForm.plan_id}
            onChange={(value) => setAssignForm((prev) => ({ ...prev, plan_id: String(value) }))}
            options={plans.map((plan) => ({
              value: plan.id,
              label: plan.name,
              description: `${plan.code} · ${rupiah.format(plan.price_monthly)} / bulan`,
            }))}
            placeholder="Cari dan pilih plan"
            searchPlaceholder="Cari plan..."
            emptyText="Plan tidak ditemukan"
          />
          <SearchableSelect
            label="Status Langganan"
            value={assignForm.status}
            onChange={(value) => setAssignForm((prev) => ({ ...prev, status: String(value || "active") }))}
            options={[
              { value: "trial", label: "Trial", description: "Akses masa uji coba." },
              { value: "active", label: "Active", description: "Akses aktif dan normal." },
              { value: "past_due", label: "Past Due", description: "Tagihan melewati jatuh tempo namun masih masa tenggang." },
              { value: "expired", label: "Expired", description: "Akses ditolak oleh middleware subscription." },
              { value: "cancelled", label: "Cancelled", description: "Langganan dihentikan." },
            ]}
            placeholder="Pilih status langganan"
            searchPlaceholder="Cari status..."
            allowClear={false}
          />
          <div className="grid grid-cols-1 md:grid-cols-2 gap-2">
            <HydrationSafeInput type="date" value={assignForm.start_at} onChange={(e) => setAssignForm((prev) => ({ ...prev, start_at: e.target.value }))} className="premium-input" aria-label="Tanggal mulai subscription" />
            <HydrationSafeInput type="date" value={assignForm.end_at} onChange={(e) => setAssignForm((prev) => ({ ...prev, end_at: e.target.value }))} className="premium-input" aria-label="Tanggal selesai subscription" />
          </div>
          <HydrationSafeInput type="date" value={assignForm.trial_end_at} onChange={(e) => setAssignForm((prev) => ({ ...prev, trial_end_at: e.target.value }))} className="premium-input" aria-label="Tanggal akhir trial" />
          <textarea value={assignForm.notes} onChange={(e) => setAssignForm((prev) => ({ ...prev, notes: e.target.value }))} placeholder="Catatan" className="premium-input" rows={3} />
          <div className="flex justify-end border-t border-slate-100 pt-4"><IconButton type="submit" label="Simpan langganan" icon={<Save size={18} />} variant="primary" /></div>
        </form>

        <div className="xl:col-span-2">
          <DataTableShell
            title="Data Langganan Instansi"
            subtitle="Kelola masa aktif, status akses, upload pembayaran, dan data subscription per instansi."
            toolbar={
              <div className="flex flex-col gap-2 sm:flex-row">
                <input value={subscriptionSearch} onChange={(e) => setSubscriptionSearch(e.target.value)} placeholder="Cari instansi, plan, status..." className="input-premium w-full sm:w-72" />
                <FilterJumlahData value={subscriptionLimit} onChange={setSubscriptionLimit} />
              </div>
            }
            footer={<Pagination page={subscriptionPage} totalPage={subscriptionTotalPage} total={subscriptionTotal} limit={subscriptionLimit} onChange={setSubscriptionPage} />}
          >
            <table>
              <thead>
                <tr>
                  <th>Instansi</th>
                  <th>Plan</th>
                  <th>Status</th>
                  <th>Periode</th>
                  <th>Akses</th>
                  <th>Upload</th>
                  <th className="text-right">Aksi</th>
                </tr>
              </thead>
              <tbody>
                {loading ? (
                  <LoadingTableRow colSpan={7} />
                ) : subscriptions.length === 0 ? (
                  <EmptyTableRow colSpan={7} />
                ) : (
                  subscriptions.map((item) => (
                    <tr key={item.id}>
                      <td className="datatable-cell-wrap font-bold text-slate-900">{item.nama_instansi || item.instansi_id}</td>
                      <td className="datatable-cell-wrap">{item.plan_name || item.plan_id}</td>
                      <td><span className="rounded-full bg-blue-50 px-3 py-1 text-xs font-bold text-blue-700">{item.status}</span></td>
                      <td className="whitespace-nowrap text-xs">{formatDate(item.start_at)} - {item.end_at ? formatDate(item.end_at) : "Unlimited"}</td>
                      <td><span className={`rounded-full px-3 py-1 text-xs font-bold ${item.is_access_allowed ? "bg-green-50 text-green-700" : "bg-red-50 text-red-700"}`}>{item.is_access_allowed ? "OK" : "Blokir"}</span></td>
                      <td><input type="file" accept=".jpg,.jpeg,.png,.pdf,.webp" className="max-w-44 text-xs" onChange={(e) => uploadProof(item.id, e.target.files?.[0])} /></td>
                      <td className="text-right">
                        <div className="flex flex-wrap justify-end gap-1">
                          <IconButton label="Detail langganan" icon={<Eye size={16} />} onClick={() => showSubscriptionDetail(item)} variant="ghost" />
                          <IconButton label="Edit langganan" icon={<Pencil size={16} />} onClick={() => editSubscription(item)} variant="warning" />
                          <IconButton label="Batalkan langganan" icon={<Trash2 size={16} />} onClick={() => deleteSubscription(item.id)} variant="danger" />
                        </div>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </DataTableShell>
        </div>
      </section>

      <DataTableShell
        title="Bukti Pembayaran"
        subtitle="Pantau pembayaran masuk dan lakukan verifikasi/reject dengan data realtime."
        toolbar={
          <div className="flex flex-col gap-2 sm:flex-row">
            <input value={paymentSearch} onChange={(e) => setPaymentSearch(e.target.value)} placeholder="Cari pembayaran..." className="input-premium w-full sm:w-72" />
            <FilterJumlahData value={paymentLimit} onChange={setPaymentLimit} />
          </div>
        }
        footer={<Pagination page={paymentPage} totalPage={paymentTotalPage} total={paymentTotal} limit={paymentLimit} onChange={setPaymentPage} />}
      >
        <table>
          <thead>
            <tr>
              <th>Instansi</th>
              <th>Plan</th>
              <th>Jumlah</th>
              <th>Status</th>
              <th>File</th>
              <th className="text-right">Aksi</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <LoadingTableRow colSpan={6} />
            ) : payments.length === 0 ? (
              <EmptyTableRow colSpan={6} message="Belum ada bukti pembayaran" />
            ) : (
              payments.map((item) => (
                <tr key={item.id}>
                  <td className="datatable-cell-wrap font-bold text-slate-900">{item.nama_instansi || item.instansi_id}</td>
                  <td className="datatable-cell-wrap">{item.plan_name || "-"}</td>
                  <td>{rupiah.format(item.amount || 0)}</td>
                  <td><span className="rounded-full bg-gray-100 px-3 py-1 text-xs font-bold">{item.payment_status}</span></td>
                  <td>{item.proof_public_url ? <a className="text-xs font-bold text-blue-600" href={item.proof_public_url} target="_blank">Lihat bukti</a> : "-"}</td>
                  <td className="text-right">
                    <div className="flex flex-wrap justify-end gap-1">
                      <IconButton label="Verifikasi pembayaran" icon={<CheckCircle2 size={16} />} onClick={() => verifyPayment(item.id, "verified")} variant="success" />
                      <IconButton label="Tolak pembayaran" icon={<XCircle size={16} />} onClick={() => verifyPayment(item.id, "rejected")} variant="danger" />
                    </div>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </DataTableShell>
    </main>
  );
}

function Input({ label, value, onChange, type = "text" }: { label: string; value: string; onChange: (value: string) => void; type?: string }) {
  return (
    <label className="text-xs text-gray-500 space-y-1">
      <span>{label}</span>
      <input type={type} value={value} onChange={(e) => onChange(e.target.value)} className="premium-input" />
    </label>
  );
}

function Check({ label, checked, onChange }: { label: string; checked: boolean; onChange: (value: boolean) => void }) {
  return (
    <label className="permission-checkbox-card cursor-pointer">
      <input className="permission-checkbox" type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} />
      <span className="font-bold text-slate-700">{label}</span>
    </label>
  );
}

function SummaryCard({ label, value, sub }: { label: string; value: string; sub: string }) {
  return (
    <div className="premium-card rounded-[1.5rem] p-5">
      <p className="text-xs font-black uppercase tracking-[0.18em] text-slate-500">{label}</p>
      <p className="mt-2 break-words text-xl font-black text-slate-950">{value}</p>
      <p className="mt-1 text-xs font-medium text-slate-500">{sub}</p>
    </div>
  );
}

function limitLabel(value: number) {
  return value <= 0 ? "Unlimited" : value.toLocaleString("id-ID");
}

function Badge({ active, children }: { active: boolean; children: React.ReactNode }) {
  return (
    <span className={`rounded-full px-2 py-1 ${active ? "bg-green-50 text-green-700" : "bg-gray-100 text-gray-400"}`}>
      {children}
    </span>
  );
}

function formatDate(value: string) {
  if (!value) return "-";
  return new Date(value).toLocaleDateString("id-ID", { day: "2-digit", month: "short", year: "numeric" });
}

function dateInput(value: string) {
  if (!value) return "";
  return new Date(value).toISOString().slice(0, 10);
}

function quotaText(used: number, limit: number) {
  return `${used}/${limit <= 0 ? "∞" : limit}`;
}

function remainText(remain: number) {
  return remain < 0 ? "Unlimited" : String(remain);
}

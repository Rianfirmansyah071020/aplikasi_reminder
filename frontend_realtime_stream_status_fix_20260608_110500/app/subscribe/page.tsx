"use client";

import { useEffect, useState } from "react";
import { SubscriptionService } from "@/services/subscription.service";
import SearchableSelect from "@/components/ui/SearchableSelect";
import { SubscriptionPlan } from "@/types/subscription";
import Swal from "sweetalert2";

const rupiah = new Intl.NumberFormat("id-ID", { style: "currency", currency: "IDR", maximumFractionDigits: 0 });

type SubscribeForm = {
  nama_instansi: string;
  alamat_instansi: string;
  telepon_instansi: string;
  nama_pengguna: string;
  nik_pengguna: string;
  telepon_pengguna: string;
  username: string;
  password: string;
  plan_id: string;
  notes: string;
};

const emptyForm: SubscribeForm = {
  nama_instansi: "",
  alamat_instansi: "",
  telepon_instansi: "",
  nama_pengguna: "",
  nik_pengguna: "",
  telepon_pengguna: "",
  username: "",
  password: "",
  plan_id: "",
  notes: "",
};

export default function SubscribePage() {
  const [plans, setPlans] = useState<SubscriptionPlan[]>([]);
  const [form, setForm] = useState<SubscribeForm>(emptyForm);
  const [proof, setProof] = useState<File | null>(null);
  const [loading, setLoading] = useState(false);
  const [waChatUrl, setWaChatUrl] = useState("");

  useEffect(() => {
    const load = async () => {
      try {
        const [planList, chat] = await Promise.all([
          SubscriptionService.publicPlans(),
          SubscriptionService.chatWhatsapp("Halo Admin, saya ingin berlangganan aplikasi."),
        ]);
        setPlans(planList.filter((item) => item.status === 1));
        setWaChatUrl(chat.url);
      } catch (error) {
        console.error(error);
      }
    };
    load();
  }, []);

  const selectedPlan = plans.find((item) => String(item.id) === form.plan_id);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.nama_instansi || !form.telepon_instansi || !form.nama_pengguna || !form.telepon_pengguna || !form.username || !form.password || !form.plan_id) {
      Swal.fire("Lengkapi data", "Instansi, pengguna, akun, dan plan wajib diisi", "warning");
      return;
    }

    const data = new FormData();
    (Object.entries(form) as [keyof SubscribeForm, string][]).forEach(([key, value]) => data.append(key, value));
    if (proof) data.append("proof", proof);

    try {
      setLoading(true);
      await SubscriptionService.register(data);
      Swal.fire("Berhasil", "Pendaftaran berhasil. Silakan tunggu verifikasi pembayaran atau login bila plan gratis/trial.", "success");
      setForm(emptyForm);
      setProof(null);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal melakukan pendaftaran";
      Swal.fire("Gagal", message, "error");
    } finally {
      setLoading(false);
    }
  };

  return (
    <main className="min-h-screen bg-gradient-to-br from-slate-950 via-slate-900 to-blue-950 text-white px-6 py-10">
      <div className="max-w-6xl mx-auto space-y-8">
        <header className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
          <div>
            <p className="text-blue-200 text-sm font-medium">Manajemen Message</p>
            <h1 className="text-3xl md:text-4xl font-bold mt-2">Berlangganan Aplikasi</h1>
            <p className="text-slate-300 mt-3 max-w-2xl">Daftarkan instansi, buat akun admin pertama, pilih plan, lalu upload bukti pembayaran. Nomor WhatsApp di halaman ini adalah nomor aplikasi, bukan nomor instansi.</p>
          </div>
          <div className="flex gap-2">
            {waChatUrl && <a href={waChatUrl} target="_blank" className="rounded-xl bg-green-500 px-4 py-2 text-sm font-semibold text-white hover:bg-green-600">Chat WA Aplikasi</a>}
            <a href="/login" className="rounded-xl bg-white/10 border border-white/20 px-4 py-2 text-sm font-semibold text-white hover:bg-white/20">Login</a>
          </div>
        </header>

        <section className="grid grid-cols-1 lg:grid-cols-3 gap-4">
          {plans.length === 0 ? (
            <div className="lg:col-span-3 rounded-3xl bg-white/10 border border-white/10 p-6 text-slate-300">Belum ada plan aktif. Hubungi admin aplikasi.</div>
          ) : plans.map((plan) => (
            <button key={plan.id} type="button" onClick={() => setForm((prev) => ({ ...prev, plan_id: String(plan.id) }))} className={`text-left rounded-3xl border p-5 transition ${form.plan_id === String(plan.id) ? "bg-blue-500/25 border-blue-300" : "bg-white/10 border-white/10 hover:bg-white/15"}`}>
              <div className="flex items-start justify-between gap-3">
                <div>
                  <h2 className="text-xl font-bold">{plan.name}</h2>
                  <p className="text-xs uppercase text-slate-300">{plan.code}</p>
                </div>
                <span className="rounded-full bg-white/10 px-3 py-1 text-xs">{form.plan_id === String(plan.id) ? "Dipilih" : "Pilih"}</span>
              </div>
              <div className="mt-4 text-2xl font-bold text-blue-100">{rupiah.format(plan.price_monthly)}<span className="text-sm font-normal text-slate-300"> / bulan</span></div>
              <p className="text-sm text-slate-300 mt-2">{plan.description || "Plan langganan aplikasi."}</p>
              <div className="grid grid-cols-2 gap-2 mt-4 text-xs text-slate-200">
                <Quota label="Contact" value={plan.max_contacts} />
                <Quota label="Petugas" value={plan.max_petugas} />
                <Quota label="Reminder" value={plan.max_reminders_per_month} />
                <Quota label="WA/Bulan" value={plan.max_whatsapp_messages_per_month} />
              </div>
            </button>
          ))}
        </section>

        <form onSubmit={submit} className="grid grid-cols-1 lg:grid-cols-2 gap-4 rounded-3xl bg-white text-slate-900 p-5 md:p-8 shadow-2xl">
          <div className="space-y-4">
            <div>
              <h2 className="text-xl font-bold">Data Instansi</h2>
              <p className="text-sm text-slate-500">Data ini langsung direlasikan ke subscription.</p>
            </div>
            <Input label="Nama Instansi" value={form.nama_instansi} onChange={(v) => setForm((p) => ({ ...p, nama_instansi: v }))} />
            <Input label="Telepon Instansi" value={form.telepon_instansi} onChange={(v) => setForm((p) => ({ ...p, telepon_instansi: v }))} />
            <label className="block text-sm text-slate-600 space-y-1">
              <span>Alamat Instansi</span>
              <textarea value={form.alamat_instansi} onChange={(e) => setForm((p) => ({ ...p, alamat_instansi: e.target.value }))} rows={4} className="w-full rounded-xl border px-3 py-2 text-slate-900" />
            </label>
          </div>

          <div className="space-y-4">
            <div>
              <h2 className="text-xl font-bold">Data Pengguna & Pembayaran</h2>
              <p className="text-sm text-slate-500">Akun ini menjadi admin pertama untuk instansi.</p>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
              <Input label="Nama Pengguna" value={form.nama_pengguna} onChange={(v) => setForm((p) => ({ ...p, nama_pengguna: v }))} />
              <Input label="NIK / ID Pengguna" value={form.nik_pengguna} onChange={(v) => setForm((p) => ({ ...p, nik_pengguna: v }))} />
              <Input label="Telepon Pengguna" value={form.telepon_pengguna} onChange={(v) => setForm((p) => ({ ...p, telepon_pengguna: v }))} />
              <Input label="Username" value={form.username} onChange={(v) => setForm((p) => ({ ...p, username: v }))} />
              <Input label="Password" type="password" value={form.password} onChange={(v) => setForm((p) => ({ ...p, password: v }))} />
              <SearchableSelect
                label="Plan"
                helperText="Pilih paket sesuai kebutuhan jumlah contact, petugas, reminder, dan quota WA/Telegram."
                value={form.plan_id}
                onChange={(value) => setForm((p) => ({ ...p, plan_id: String(value) }))}
                options={plans.map((plan) => ({
                  value: plan.id,
                  label: plan.name,
                  description: `${plan.code} · ${rupiah.format(plan.price_monthly)} / bulan`,
                }))}
                placeholder="Cari dan pilih plan"
                searchPlaceholder="Cari plan langganan..."
                emptyText="Plan aktif tidak ditemukan"
              />
            </div>
            {selectedPlan && <div className="rounded-2xl bg-blue-50 p-4 text-sm text-blue-900">Plan dipilih: <b>{selectedPlan.name}</b> — {rupiah.format(selectedPlan.price_monthly)} / bulan</div>}
            <label className="block text-sm text-slate-600 space-y-1">
              <span>Bukti Pembayaran</span>
              <input type="file" accept=".jpg,.jpeg,.png,.pdf,.webp" onChange={(e) => setProof(e.target.files?.[0] ?? null)} className="w-full rounded-xl border px-3 py-2" />
            </label>
            <label className="block text-sm text-slate-600 space-y-1">
              <span>Catatan</span>
              <textarea value={form.notes} onChange={(e) => setForm((p) => ({ ...p, notes: e.target.value }))} rows={3} className="w-full rounded-xl border px-3 py-2 text-slate-900" />
            </label>
            <button disabled={loading} className="w-full rounded-xl bg-blue-600 text-white py-3 font-semibold hover:bg-blue-700 disabled:opacity-60">{loading ? "Mengirim..." : "Daftar Berlangganan"}</button>
          </div>
        </form>
      </div>
    </main>
  );
}

function Input({ label, value, onChange, type = "text" }: { label: string; value: string; onChange: (value: string) => void; type?: string }) {
  return (
    <label className="block text-sm text-slate-600 space-y-1">
      <span>{label}</span>
      <input type={type} value={value} onChange={(e) => onChange(e.target.value)} className="w-full rounded-xl border px-3 py-2 text-slate-900" />
    </label>
  );
}

function Quota({ label, value }: { label: string; value: number }) {
  return <div className="rounded-xl bg-white/10 border border-white/10 px-3 py-2"><div className="text-slate-300">{label}</div><div className="font-semibold">{value <= 0 ? "Unlimited" : value}</div></div>;
}

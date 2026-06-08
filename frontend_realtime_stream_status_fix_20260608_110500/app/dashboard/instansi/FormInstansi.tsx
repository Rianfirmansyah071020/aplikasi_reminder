"use client";

import { useEffect, useState } from "react";
import IconButton from "@/components/ui/IconButton";
import SearchableSelect from "@/components/ui/SearchableSelect";
import { normalizeTelegramToken } from "@/services/instansi.service";
import type { Instansi, InstansiForm } from "@/types/instansi";
import { Save } from "lucide-react";

type Props = {
  onSubmit: (data: InstansiForm) => void;
  initialData?: Instansi | null;
};

export default function FormInstansi({ onSubmit, initialData }: Props) {
  const [form, setForm] = useState<InstansiForm>({
    nama_instansi: "",
    token_instansi: "",
    token_telegram_bot: "",
    alamat_instansi: "",
    telepon_instansi: "",
    status: 1,
  });

  useEffect(() => {
    if (initialData) {
      setForm({
        nama_instansi: initialData.nama_instansi ?? "",
        token_instansi: initialData.token_instansi ?? "",
        token_telegram_bot: "",
        alamat_instansi: initialData.alamat_instansi ?? "",
        telepon_instansi: initialData.telepon_instansi ?? "",
        status: initialData.status ?? 1,
      });
    } else {
      setForm({ nama_instansi: "", token_instansi: "", token_telegram_bot: "", alamat_instansi: "", telepon_instansi: "", status: 1 });
    }
  }, [initialData]);

  const handleChange = (event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) => {
    const { name, value } = event.target;
    setForm((prev) => ({ ...prev, [name]: name === "status" ? Number(value) : value }));
  };

  const handleSubmit = (event: React.FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!form.nama_instansi.trim() || !form.token_instansi.trim()) {
      alert("Nama instansi dan token wajib diisi");
      return;
    }
    onSubmit({ ...form, token_telegram_bot: normalizeTelegramToken(form.token_telegram_bot) });
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5 text-slate-900" noValidate>
      <div className="rounded-3xl border border-slate-200 bg-gradient-to-br from-blue-50 via-white to-violet-50 p-5 shadow-sm">
        <p className="text-xs font-black uppercase tracking-[0.22em] text-blue-700">Instansi Form</p>
        <h2 className="mt-2 text-xl font-black text-slate-950">{initialData ? "Edit Instansi" : "Tambah Instansi"}</h2>
        <p className="mt-1 text-sm leading-6 text-slate-500">Lengkapi identitas tenant dan channel komunikasi. Saat edit, token Telegram boleh dikosongkan agar token lama tetap dipakai.</p>
      </div>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <Field label="Nama Instansi">
          <input type="text" name="nama_instansi" value={form.nama_instansi} onChange={handleChange} placeholder="Masukkan nama instansi" className="premium-input" />
        </Field>
        <Field label="Token Instansi">
          <input type="text" name="token_instansi" value={form.token_instansi} onChange={handleChange} placeholder="Contoh: RSUD_PAR" className="premium-input" />
        </Field>
        <Field label="Telepon Instansi">
          <input type="text" name="telepon_instansi" value={form.telepon_instansi} onChange={handleChange} placeholder="Contoh: 0751123456" className="premium-input" />
        </Field>
        <Field label="Token Bot Telegram Instansi" helper="Masukkan token mentah dari BotFather tanpa awalan bot.">
          <input type="password" name="token_telegram_bot" value={form.token_telegram_bot} onChange={handleChange} placeholder="123456789:AA..." className="premium-input" autoComplete="new-password" />
        </Field>
      </div>

      <Field label="Alamat Instansi">
        <textarea name="alamat_instansi" value={form.alamat_instansi} onChange={handleChange} placeholder="Masukkan alamat instansi" rows={4} className="premium-input" />
      </Field>

      <SearchableSelect
        label="Status Instansi"
        value={form.status}
        onChange={(value) => setForm((prev) => ({ ...prev, status: Number(value || 0) }))}
        options={[
          { value: 1, label: "Aktif", description: "Data dapat digunakan di seluruh fitur aplikasi." },
          { value: 0, label: "Nonaktif", description: "Data disimpan tetapi tidak digunakan di proses aktif." },
        ]}
        placeholder="Pilih status instansi"
        searchPlaceholder="Cari status..."
        allowClear={false}
      />

      <div className="flex justify-end border-t border-slate-100 pt-4">
        <IconButton type="submit" label="Simpan instansi" icon={<Save size={18} />} variant="primary" />
      </div>
    </form>
  );
}

function Field({ label, helper, children }: { label: string; helper?: string; children: React.ReactNode }) {
  return (
    <label className="block space-y-1 text-sm font-bold text-slate-700">
      <span>{label}</span>
      {children}
      {helper ? <span className="block text-xs font-medium leading-5 text-slate-500">{helper}</span> : null}
    </label>
  );
}

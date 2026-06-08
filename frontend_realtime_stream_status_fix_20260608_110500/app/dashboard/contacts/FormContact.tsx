"use client";

import { useEffect, useMemo, useState, type ChangeEvent, type FormEvent, type ReactNode } from "react";
import { AlertCircle, CheckCircle2, ContactRound, Hash, Phone, Send } from "lucide-react";
import { Contact, ContactForm } from "@/types/contact";
import type { FieldErrorMap } from "@/lib/error";
import type { OptionItem } from "@/types/api.type";
import SearchableSelect from "@/components/ui/SearchableSelect";
import IconButton from "@/components/ui/IconButton";

type Props = {
  onSubmit: (data: ContactForm) => Promise<void> | void;
  initialData?: Contact | null;
  submitting?: boolean;
  fieldErrors?: FieldErrorMap;
  isSuperAdmin?: boolean;
  instansiOptions?: OptionItem[];
};

const defaultForm: ContactForm = {
  instansi_id: "",
  name: "",
  identifier: "",
  phone: "",
  chat_id: "",
  status: 1,
};

export default function FormContact({ onSubmit, initialData, submitting = false, fieldErrors = {}, isSuperAdmin = false, instansiOptions = [] }: Props) {
  const [form, setForm] = useState<ContactForm>(defaultForm);
  const [clientErrors, setClientErrors] = useState<FieldErrorMap>({});

  useEffect(() => {
    if (initialData) {
      setForm({
        instansi_id: initialData.instansi_id ?? "",
        name: initialData.name ?? "",
        identifier: initialData.identifier ?? "",
        phone: initialData.phone ?? "",
        chat_id: initialData.chat_id && String(initialData.chat_id) !== "0" ? String(initialData.chat_id) : "",
        status: initialData.status ?? 1,
      });
      setClientErrors({});
      return;
    }
    setForm(defaultForm);
    setClientErrors({});
  }, [initialData]);

  const errors = useMemo(() => ({ ...clientErrors, ...fieldErrors }), [clientErrors, fieldErrors]);

  const handleChange = (event: ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    const { name, value } = event.target;
    setForm((prev) => ({ ...prev, [name]: name === "status" ? Number(value) : value }));
    setClientErrors((prev) => ({ ...prev, [name]: "" }));
  };

  const validate = () => {
    const next: FieldErrorMap = {};
    if (isSuperAdmin && !form.instansi_id) next.instansi_id = "Instansi wajib dipilih untuk super admin.";
    if (!form.name.trim()) next.name = "Nama contact wajib diisi.";
    if (!form.identifier.trim()) next.identifier = "Identifier wajib diisi.";
    if (!form.phone.trim()) next.phone = "Nomor WhatsApp wajib diisi.";
    if (form.phone.trim() && !/^(0|62|\+62)\d{8,15}$/.test(form.phone.trim())) {
      next.phone = "Gunakan format nomor Indonesia, contoh 08123456789 atau 628123456789.";
    }
    if (form.chat_id.trim() && !/^-?\d+$/.test(form.chat_id.trim())) {
      next.chat_id = "Chat ID Telegram harus berupa angka. Chat ID bukan nomor WhatsApp.";
    }
    setClientErrors(next);
    return Object.keys(next).length === 0;
  };

  const handleSubmit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!validate()) return;
    const payload: ContactForm = {
      ...(isSuperAdmin ? { instansi_id: Number(form.instansi_id) } : {}),
      name: form.name.trim(),
      identifier: form.identifier.trim(),
      phone: form.phone.trim(),
      chat_id: form.chat_id.trim(),
      status: Number(form.status),
    };
    await onSubmit(payload);
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5 text-slate-900" noValidate>
      <div className="rounded-3xl border border-slate-200 bg-gradient-to-br from-blue-50 via-white to-violet-50 p-5 shadow-sm">
        <div className="flex items-start gap-3">
          <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-blue-600 text-white shadow-lg shadow-blue-600/20">
            <ContactRound size={20} />
          </div>
          <div>
            <h2 className="text-lg font-black text-slate-900">{initialData ? "Edit Contact" : "Tambah Contact"}</h2>
            <p className="mt-1 text-sm leading-6 text-slate-500">
              Data contact dipakai untuk reminder, WhatsApp, Telegram, dan validasi target pengiriman. Field relasi memakai label tenant, bukan raw ID.
            </p>
          </div>
        </div>
      </div>

      {Object.keys(fieldErrors).length > 0 ? (
        <div className="flex gap-3 rounded-2xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-700">
          <AlertCircle className="mt-0.5 shrink-0" size={18} />
          <div>
            <p className="font-black">Validasi backend gagal</p>
            <p className="mt-1">Perbaiki field yang ditandai, lalu simpan kembali.</p>
          </div>
        </div>
      ) : null}

      {isSuperAdmin ? (
        <SearchableSelect
          label="Instansi"
          value={form.instansi_id || ""}
          onChange={(value) => {
            setForm((prev) => ({ ...prev, instansi_id: value ? Number(value) : "" }));
            setClientErrors((prev) => ({ ...prev, instansi_id: "" }));
          }}
          options={instansiOptions}
          placeholder="Pilih instansi pemilik contact"
          searchPlaceholder="Cari instansi..."
          helperText="Hanya super admin yang dapat memilih instansi. User tenant otomatis memakai instansi login."
          error={errors.instansi_id}
          allowClear={false}
        />
      ) : null}

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <Field icon={<ContactRound size={17} />} label="Nama Contact" error={errors.name} required>
          <input name="name" value={form.name} onChange={handleChange} placeholder="Contoh: Budi Santoso" className="input-premium w-full" aria-invalid={Boolean(errors.name)} />
        </Field>

        <Field icon={<Hash size={17} />} label="Identifier" error={errors.identifier} required>
          <input name="identifier" value={form.identifier} onChange={handleChange} placeholder="Contoh: NIK / ID pelanggan" className="input-premium w-full" aria-invalid={Boolean(errors.identifier)} />
        </Field>

        <Field icon={<Phone size={17} />} label="Nomor WhatsApp" error={errors.phone} required>
          <input name="phone" value={form.phone} onChange={handleChange} placeholder="08123456789 atau 628123456789" className="input-premium w-full" aria-invalid={Boolean(errors.phone)} />
          <p className="mt-1 text-xs text-slate-500">Nomor akan dinormalisasi backend ke format Indonesia yang valid.</p>
        </Field>

        <Field icon={<Send size={17} />} label="Chat ID Telegram" error={errors.chat_id}>
          <input name="chat_id" value={form.chat_id} onChange={handleChange} placeholder="User: 123456789, grup: -1001234567890" className="input-premium w-full" aria-invalid={Boolean(errors.chat_id)} />
          <p className="mt-1 text-xs text-slate-500">Chat ID bukan nomor HP. Tujuan harus pernah membuka atau menambahkan bot Telegram.</p>
        </Field>
      </div>

      <SearchableSelect
        label="Status Contact"
        value={form.status}
        onChange={(value) => setForm((prev) => ({ ...prev, status: Number(value || 0) }))}
        options={[
          { value: 1, label: "Aktif", description: "Contact dapat digunakan untuk reminder dan test channel." },
          { value: 0, label: "Nonaktif", description: "Contact disimpan tetapi tidak digunakan di proses aktif." },
        ]}
        placeholder="Pilih status contact"
        searchPlaceholder="Cari status..."
        allowClear={false}
        error={errors.status}
      />

      <div className="flex justify-end">
        <IconButton label={submitting ? "Menyimpan contact" : "Simpan contact"} icon={<CheckCircle2 size={18} />} type="submit" disabled={submitting} variant="primary" />
      </div>
    </form>
  );
}

function Field({ icon, label, children, error, required }: { icon: ReactNode; label: string; children: ReactNode; error?: string; required?: boolean }) {
  return (
    <div className="space-y-1.5">
      <label className="flex items-center gap-2 text-sm font-bold text-slate-700">
        <span className="text-blue-600">{icon}</span>
        {label}
        {required ? <span className="text-rose-500">*</span> : null}
      </label>
      {children}
      {error ? <p className="text-xs font-semibold text-rose-600">{error}</p> : null}
    </div>
  );
}

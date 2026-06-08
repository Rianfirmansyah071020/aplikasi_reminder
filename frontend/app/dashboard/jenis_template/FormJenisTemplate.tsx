"use client";

import { useEffect, useState } from "react";
import IconButton from "@/components/ui/IconButton";
import SearchableSelect from "@/components/ui/SearchableSelect";
import type { JenisTemplate, JenisTemplateForm } from "@/types/jenisTemplate";
import { Save } from "lucide-react";

type Props = {
  onSubmit: (data: JenisTemplateForm) => void;
  initialData?: JenisTemplate | null;
};

export default function FormJenisTemplate({ onSubmit, initialData }: Props) {
  const [form, setForm] = useState<JenisTemplateForm>({ nama_template: "", status: 1 });

  useEffect(() => {
    if (initialData) {
      setForm({ nama_template: initialData.nama_template ?? "", status: initialData.status ?? 1 });
    } else {
      setForm({ nama_template: "", status: 1 });
    }
  }, [initialData]);

  const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = event.target;
    setForm((prev) => ({ ...prev, [name]: name === "status" ? Number(value) : value }));
  };

  return (
    <form onSubmit={(event) => { event.preventDefault(); onSubmit(form); }} className="space-y-5 text-slate-900" noValidate>
      <div className="rounded-3xl border border-slate-200 bg-gradient-to-br from-blue-50 via-white to-violet-50 p-5 shadow-sm">
        <p className="text-xs font-black uppercase tracking-[0.22em] text-blue-700">Master Form</p>
        <h2 className="mt-2 text-xl font-black text-slate-950">{initialData ? "Edit Jenis Template" : "Tambah Jenis Template"}</h2>
        <p className="mt-1 text-sm leading-6 text-slate-500">Kategori template yang dipakai saat memilih pesan otomatis.</p>
      </div>

      <label className="block space-y-1 text-sm font-bold text-slate-700">
        <span>Nama Jenis Template</span>
        <input name="nama_template" value={form.nama_template} onChange={handleChange} placeholder="Masukkan nama template" className="premium-input" />
      </label>

      <SearchableSelect
        label="Status Jenis Template"
        value={form.status}
        onChange={(value) => setForm((prev) => ({ ...prev, status: Number(value || 0) }))}
        options={[
          { value: 1, label: "Aktif", description: "Data dapat digunakan di seluruh fitur aplikasi." },
          { value: 0, label: "Nonaktif", description: "Data disimpan tetapi tidak digunakan di proses aktif." },
        ]}
        placeholder="Pilih status"
        searchPlaceholder="Cari status..."
        allowClear={false}
      />

      <div className="flex justify-end border-t border-slate-100 pt-4">
        <IconButton type="submit" label="Simpan jenis template" icon={<Save size={18} />} variant="primary" />
      </div>
    </form>
  );
}

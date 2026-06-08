"use client";

import { useEffect, useState } from "react";
import IconButton from "@/components/ui/IconButton";
import SearchableSelect from "@/components/ui/SearchableSelect";
import type { JenisAplikasi, JenisAplikasiForm } from "@/types/jenisAplikasi";
import { Save } from "lucide-react";

type Props = {
  onSubmit: (data: JenisAplikasiForm) => void;
  initialData?: JenisAplikasi | null;
};

export default function FormJenisAplikasi({ onSubmit, initialData }: Props) {
  const [form, setForm] = useState<JenisAplikasiForm>({ nama_aplikasi: "", status: 1 });

  useEffect(() => {
    if (initialData) {
      setForm({ nama_aplikasi: initialData.nama_aplikasi ?? "", status: initialData.status ?? 1 });
    } else {
      setForm({ nama_aplikasi: "", status: 1 });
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
        <h2 className="mt-2 text-xl font-black text-slate-950">{initialData ? "Edit Jenis Aplikasi" : "Tambah Jenis Aplikasi"}</h2>
        <p className="mt-1 text-sm leading-6 text-slate-500">Kategori aplikasi untuk grouping fitur dan permission.</p>
      </div>

      <label className="block space-y-1 text-sm font-bold text-slate-700">
        <span>Nama Jenis Aplikasi</span>
        <input name="nama_aplikasi" value={form.nama_aplikasi} onChange={handleChange} placeholder="Masukkan nama aplikasi" className="premium-input" />
      </label>

      <SearchableSelect
        label="Status Jenis Aplikasi"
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
        <IconButton type="submit" label="Simpan jenis aplikasi" icon={<Save size={18} />} variant="primary" />
      </div>
    </form>
  );
}

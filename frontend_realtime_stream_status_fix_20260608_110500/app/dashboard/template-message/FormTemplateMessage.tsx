"use client";

import { useEffect, useState } from "react";
import IconButton from "@/components/ui/IconButton";
import SearchableSelect from "@/components/ui/SearchableSelect";
import { JenisTemplateService } from "@/services/jenisTemplate.service";
import type { TemplateMessage, TemplateMessageForm } from "@/types/templateMessage";
import { Save } from "lucide-react";

type JenisTemplate = {
  id: number;
  nama_template: string;
};

type Props = {
  onSubmit: (data: TemplateMessageForm) => void;
  initialData?: TemplateMessage | null;
};

export default function FormTemplateMessage({ onSubmit, initialData }: Props) {
  const [form, setForm] = useState<TemplateMessageForm>({ id_jenis_template: 0, message: "", status: 1 });
  const [jenisTemplate, setJenisTemplate] = useState<JenisTemplate[]>([]);

  useEffect(() => {
    const fetchJenis = async () => {
      try {
        const res = await JenisTemplateService.getAll({ page: 1, limit: 200, active_only: true });
        setJenisTemplate(Array.isArray(res.data) ? res.data : []);
      } catch {
        setJenisTemplate([]);
      }
    };
    fetchJenis();
  }, []);

  useEffect(() => {
    if (initialData) {
      setForm({ id_jenis_template: initialData.id_jenis_template ?? 0, message: initialData.message ?? "", status: initialData.status ?? 1 });
    } else {
      setForm({ id_jenis_template: 0, message: "", status: 1 });
    }
  }, [initialData]);

  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault();
    onSubmit({ id_jenis_template: Number(form.id_jenis_template), message: form.message, status: Number(form.status) });
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5 text-slate-900" noValidate>
      <div className="rounded-3xl border border-slate-200 bg-gradient-to-br from-blue-50 via-white to-violet-50 p-5 shadow-sm">
        <p className="text-xs font-black uppercase tracking-[0.22em] text-blue-700">Template Form</p>
        <h2 className="mt-2 text-xl font-black text-slate-950">{initialData ? "Edit Template Message" : "Tambah Template Message"}</h2>
        <p className="mt-1 text-sm leading-6 text-slate-500">Hubungkan template ke jenis template dan tulis isi pesan dengan struktur yang mudah dipakai ulang.</p>
      </div>

      <SearchableSelect
        label="Jenis Template"
        helperText="Setiap template pesan hanya boleh terhubung ke satu jenis template agar pemanggilan otomatis tetap jelas."
        value={form.id_jenis_template}
        onChange={(value) => setForm((prev) => ({ ...prev, id_jenis_template: Number(value || 0) }))}
        options={jenisTemplate.map((item) => ({ value: item.id, label: item.nama_template }))}
        placeholder="Cari dan pilih jenis template"
        searchPlaceholder="Cari jenis template..."
        emptyText="Jenis template tidak ditemukan"
      />

      <label className="block space-y-1 text-sm font-bold text-slate-700">
        <span>Isi Pesan Template</span>
        <textarea value={form.message} onChange={(event) => setForm((prev) => ({ ...prev, message: event.target.value }))} placeholder="Tulis isi pesan template di sini..." className="premium-input min-h-48" rows={8} />
      </label>

      <SearchableSelect
        label="Status Template"
        value={form.status}
        onChange={(value) => setForm((prev) => ({ ...prev, status: Number(value || 0) }))}
        options={[
          { value: 1, label: "Aktif", description: "Template dapat dipakai saat membuat reminder." },
          { value: 0, label: "Nonaktif", description: "Template disimpan tetapi tidak dipakai otomatis." },
        ]}
        placeholder="Pilih status template"
        searchPlaceholder="Cari status..."
        allowClear={false}
      />

      <div className="flex justify-end border-t border-slate-100 pt-4">
        <IconButton type="submit" label="Simpan template message" icon={<Save size={18} />} variant="primary" />
      </div>
    </form>
  );
}

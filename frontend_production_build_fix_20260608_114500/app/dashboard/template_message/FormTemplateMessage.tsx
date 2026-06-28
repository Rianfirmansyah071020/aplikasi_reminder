"use client";

import { useEffect, useState } from "react";
import { TemplateMessage, TemplateMessageForm } from "@/types/templateMessage";
import { JenisTemplateService } from "@/services/jenisTemplate.service";
import SearchableSelect from "@/components/ui/SearchableSelect";

type JenisTemplate = {
  id: number;
  nama_template: string;
};

type Props = {
  onSubmit: (data: TemplateMessageForm) => void;
  initialData?: TemplateMessage | null;
};

export default function FormTemplateMessage({ onSubmit, initialData }: Props) {
  // ========================
  // STATE
  // ========================
  const [form, setForm] = useState<TemplateMessageForm>({
    id_jenis_template: 0,
    message: "",
    status: 1,
  });

  const [jenisTemplate, setJenisTemplate] = useState<JenisTemplate[]>([]);

  // ========================
  // FETCH JENIS TEMPLATE
  // ========================
  useEffect(() => {
    const fetchJenis = async () => {
      const res = await JenisTemplateService.getAll({ page: 1, limit: 200, active_only: true });
      setJenisTemplate(res.data);
    };

    fetchJenis();
  }, []);

  // ========================
  // SET EDIT / RESET FORM
  // ========================
  useEffect(() => {
    if (initialData) {
      setForm({
        id_jenis_template: initialData.id_jenis_template ?? 0,
        message: initialData.message ?? "",
        status: initialData.status ?? 1,
      });
    } else {
      setForm({
        id_jenis_template: 0,
        message: "",
        status: 1,
      });
    }
  }, [initialData]);

  // ========================
  // HANDLE CHANGE
  // ========================
  const handleChange = (
    e: React.ChangeEvent<HTMLSelectElement | HTMLTextAreaElement>,
  ) => {
    const { name, value } = e.target;

    setForm((prev) => ({
      ...prev,
      [name]:
        name === "id_jenis_template" || name === "status"
          ? Number(value)
          : value,
    }));
  };

  // ========================
  // SUBMIT
  // ========================
  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    onSubmit({
      id_jenis_template: Number(form.id_jenis_template),
      message: form.message,
      status: Number(form.status),
    });
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-5 text-black">
      {/* TITLE */}
      <h2 className="text-lg font-semibold">
        {initialData ? "Edit Template" : "Tambah Template"}
      </h2>

      {/* ================= JENIS TEMPLATE ================= */}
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

      {/* ================= MESSAGE ================= */}
      <div className="flex flex-col gap-1">
        <label className="text-sm font-medium">Isi Pesan Template</label>
        <textarea
          name="message"
          value={form.message}
          onChange={handleChange}
          placeholder="Tulis isi pesan template di sini..."
          className="w-full border p-2 rounded-xl focus:ring-2 focus:ring-blue-500 outline-none"
          rows={8}
        />
      </div>

      {/* ================= STATUS ================= */}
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

      {/* BUTTON */}
      <button className="w-full bg-blue-600 hover:bg-blue-700 transition text-white py-2 rounded-xl font-medium">
        Simpan
      </button>
    </form>
  );
}

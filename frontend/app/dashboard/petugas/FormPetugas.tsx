"use client";

import IconButton from "@/components/ui/IconButton";
import SearchableSelect from "@/components/ui/SearchableSelect";
import { InstansiService } from "@/services/instansi.service";
import { Instansi } from "@/types/instansi";
import { Petugas, PetugasForm } from "@/types/petugas";
import { Save } from "lucide-react";
import { useEffect, useRef, useState } from "react";

type Props = {
  onSubmit: (data: PetugasForm & { akun?: any }) => void | Promise<void>;
  initialData?: Petugas | null;
};

export default function FormPetugas({ onSubmit, initialData }: Props) {
  const [form, setForm] = useState<PetugasForm>({
    instansi_id: undefined,
    nama_petugas: "",
    nik_petugas: "",
    telepon_petugas: "",
    status_petugas: 1,
  });
  const [akun, setAkun] = useState({ username: "", password: "" });
  const [search, setSearch] = useState("");
  const [contacts, setContacts] = useState<Instansi[]>([]);
  const [loadingContact, setLoadingContact] = useState(false);
  const [openDropdown, setOpenDropdown] = useState(false);
  const debounceRef = useRef<NodeJS.Timeout | null>(null);
  const isEdit = !!initialData;

  const loadContacts = async (keyword: string) => {
    try {
      setLoadingContact(true);
      const res = await InstansiService.getAll({ page: 1, limit: 10, search: keyword, active_only: true });
      setContacts(res.data);
    } catch (error) {
      console.error("Gagal mengambil instansi:", error);
      setContacts([]);
    } finally {
      setLoadingContact(false);
    }
  };

  useEffect(() => {
    if (!openDropdown) return;
    if (debounceRef.current) clearTimeout(debounceRef.current);
    debounceRef.current = setTimeout(() => void loadContacts(search), 350);
    return () => {
      if (debounceRef.current) clearTimeout(debounceRef.current);
    };
  }, [search, openDropdown]);

  useEffect(() => {
    if (initialData) {
      setForm({
        instansi_id: initialData.instansi_id,
        nama_petugas: initialData.nama_petugas || "",
        nik_petugas: initialData.nik_petugas || "",
        telepon_petugas: initialData.telepon_petugas || "",
        status_petugas: initialData.status_petugas,
      });

      const namaInstansi = initialData.instansi?.nama_instansi || initialData.nama_instansi || "";
      const alamatInstansi = initialData.instansi?.alamat_instansi || "";
      setSearch(namaInstansi ? [namaInstansi, alamatInstansi].filter(Boolean).join(" - ") : "");
      if (initialData.instansi_id && namaInstansi) {
        setContacts((prev) => {
          const exists = prev.some((item) => item.id === initialData.instansi_id);
          if (exists) return prev;
          return [
            {
              id: initialData.instansi_id,
              nama_instansi: namaInstansi,
              alamat_instansi: alamatInstansi,
            } as Instansi,
            ...prev,
          ];
        });
      }

      setAkun({ username: initialData.akun?.username || "", password: "" });
    } else {
      setForm({ instansi_id: undefined, nama_petugas: "", nik_petugas: "", telepon_petugas: "", status_petugas: 1 });
      setAkun({ username: "", password: "" });
      setSearch("");
    }
  }, [initialData]);

  const selectContact = (instansi: Instansi) => {
    setForm((prev) => ({ ...prev, instansi_id: instansi.id }));
    setSearch(`${instansi.nama_instansi} - ${instansi.alamat_instansi || "-"}`);
    setOpenDropdown(false);
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement | HTMLSelectElement>) => {
    const { name, value } = e.target;
    setForm((prev) => ({
      ...prev,
      [name]: name === "status_petugas" ? Number(value) : name === "nik_petugas" || name === "telepon_petugas" ? value.replace(/\D/g, "") : value,
    }));
  };

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const payload: PetugasForm & { akun?: { username: string; password: string } } = { ...form };
    if (!isEdit && (akun.username || akun.password)) payload.akun = akun;
    await onSubmit(payload);
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-6 text-slate-900">
      <div className="rounded-[1.5rem] border border-slate-200 bg-white/80 p-5 shadow-sm">
        <p className="text-xs font-black uppercase tracking-[0.2em] text-blue-600">Data Petugas</p>
        <h2 className="mt-2 text-2xl font-black text-slate-950">{isEdit ? "Edit Petugas" : "Tambah Petugas"}</h2>
        <p className="mt-1 text-sm text-slate-500">Form dibuat dua kolom di desktop dan tetap nyaman di layar kecil.</p>
      </div>

      <section className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div className="relative md:col-span-2">
          <label className="mb-1 block text-sm font-bold text-slate-700">Instansi</label>
          <input
            type="text"
            value={search}
            placeholder="Cari instansi..."
            onFocus={() => setOpenDropdown(true)}
            onChange={(e) => {
              setSearch(e.target.value);
              setOpenDropdown(true);
            }}
            className="premium-input px-4 py-3 text-sm"
          />
          {openDropdown && (
            <div className="absolute z-20 mt-2 max-h-64 w-full overflow-auto rounded-2xl border border-slate-200 bg-white shadow-2xl">
              {loadingContact ? (
                <div className="p-4 text-sm text-slate-500">Memuat data...</div>
              ) : contacts.length === 0 ? (
                <div className="p-4 text-sm text-slate-500">Data instansi tidak ditemukan</div>
              ) : (
                contacts.map((c) => (
                  <button key={c.id} type="button" onClick={() => selectContact(c)} className="block w-full border-b border-slate-100 p-4 text-left transition last:border-0 hover:bg-blue-50">
                    <span className="block font-bold text-slate-900">{c.nama_instansi}</span>
                    <span className="text-xs text-slate-500">{c.alamat_instansi || "-"}</span>
                  </button>
                ))
              )}
            </div>
          )}
        </div>

        <Field label="Nama Petugas" name="nama_petugas" value={form.nama_petugas} onChange={handleChange} placeholder="Masukkan nama petugas" />
        <Field label="NIK" name="nik_petugas" value={form.nik_petugas} onChange={handleChange} placeholder="Masukkan NIK" />
        <Field label="No. Telepon" name="telepon_petugas" value={form.telepon_petugas} onChange={handleChange} placeholder="Contoh: 08123456789" />
        <SearchableSelect
          label="Status Petugas"
          value={form.status_petugas}
          onChange={(value) => setForm((prev) => ({ ...prev, status_petugas: Number(value || 0) }))}
          options={[
            { value: 1, label: "Aktif", description: "Petugas bisa login dan mengelola data sesuai role." },
            { value: 0, label: "Nonaktif", description: "Petugas diblokir dari akses aplikasi." },
          ]}
          placeholder="Pilih status petugas"
          searchPlaceholder="Cari status..."
          allowClear={false}
        />
      </section>

      {!isEdit ? (
        <section className="grid grid-cols-1 gap-4 rounded-[1.25rem] border border-dashed border-slate-300 bg-slate-50/80 p-4 md:grid-cols-2">
          <Field label="Username Akun" name="username" value={akun.username} onChange={(event) => setAkun((prev) => ({ ...prev, username: event.target.value }))} placeholder="Opsional" />
          <Field label="Password Akun" name="password" type="password" value={akun.password} onChange={(event) => setAkun((prev) => ({ ...prev, password: event.target.value }))} placeholder="Opsional" />
        </section>
      ) : null}

      <div className="flex justify-end">
        <IconButton label="Simpan petugas" icon={<Save size={18} />} type="submit" variant="primary" />
      </div>
    </form>
  );
}

function Field({ label, className = "", ...props }: React.InputHTMLAttributes<HTMLInputElement> & { label: string }) {
  return (
    <label className={`space-y-1 text-sm font-bold text-slate-700 ${className}`}>
      <span>{label}</span>
      <input {...props} className="premium-input px-4 py-3 text-sm" />
    </label>
  );
}

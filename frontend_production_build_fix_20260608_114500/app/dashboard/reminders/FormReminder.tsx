"use client";

import { useEffect, useMemo, useState } from "react";
import { Check, Globe2, Save, Search, Users, UserRound, UsersRound, X } from "lucide-react";
import { ReminderForm, ReminderTargetMode } from "@/types/reminder";
import { ContactService } from "@/services/contact.service";
import { TemplateMessageService } from "@/services/templateMessage.service";
import { JenisTemplateService } from "@/services/jenisTemplate.service";
import SearchableSelect from "@/components/ui/SearchableSelect";
import IconButton from "@/components/ui/IconButton";
import HydrationSafeInput from "@/components/ui/HydrationSafeInput";

type Contact = {
  id: number;
  name: string;
  identifier: string;
  phone: string;
  chat_id?: string;
};

type JenisTemplate = {
  id: number;
  nama_template: string;
};

type ReminderInitial = Partial<ReminderForm> & {
  id_jenis_template?: number;
  waktu_kirim_reminder?: string;
};

type Props = {
  onSubmit: (data: ReminderForm & { type: number }) => void;
  initialData?: ReminderInitial | null;
};

export default function FormReminder({ onSubmit, initialData }: Props) {
  const [form, setForm] = useState<ReminderForm>({
    target_mode: "one",
    id_contact: 0,
    id_contacts: [],
    pesan_reminder: "",
    tanggal_mulai: "",
    jumlah_pengulangan: 1,
    interval_hari: 1,
    status_reminder: "pending",
  });

  const [contacts, setContacts] = useState<Contact[]>([]);
  const [jenisTemplates, setJenisTemplates] = useState<JenisTemplate[]>([]);
  const [search, setSearch] = useState("");
  const [type, setType] = useState<number | "">("");
  const [cache, setCache] = useState<Record<number, string>>({});
  const [loadingContacts, setLoadingContacts] = useState(false);

  const targetMode = form.target_mode ?? "one";
  const selectedIds = form.id_contacts ?? [];

  const formatDateInput = (date?: string) => {
    if (!date) return "";
    try {
      return new Date(date).toISOString().split("T")[0];
    } catch {
      return "";
    }
  };

  useEffect(() => {
    const load = async () => {
      try {
        setLoadingContacts(true);
        const [contactRes, jenisRes] = await Promise.all([
          ContactService.getAll({ page: 1, limit: 200, active_only: true }),
          JenisTemplateService.getAll({ page: 1, limit: 100, active_only: true }),
        ]);

        setContacts(contactRes.data ?? []);
        setJenisTemplates(jenisRes.data ?? []);
      } catch (err) {
        console.error(err);
        setContacts([]);
        setJenisTemplates([]);
      } finally {
        setLoadingContacts(false);
      }
    };

    load();
  }, []);

  useEffect(() => {
    if (!initialData) return;

    const idContact = initialData.id_contact ?? 0;
    setForm({
      target_mode: initialData.target_mode ?? "one",
      id_contact: idContact,
      id_contacts: initialData.id_contacts ?? (idContact ? [idContact] : []),
      pesan_reminder: initialData.pesan_reminder ?? "",
      tanggal_mulai: formatDateInput(
        initialData.tanggal_mulai || initialData.waktu_kirim_reminder,
      ),
      jumlah_pengulangan: initialData.jumlah_pengulangan ?? 1,
      interval_hari: initialData.interval_hari ?? 1,
      status_reminder: initialData.status_reminder ?? "pending",
    });

    if (initialData.id_jenis_template) setType(initialData.id_jenis_template);
  }, [initialData]);

  const filteredContacts = useMemo(() => {
    const q = search.trim().toLowerCase();
    if (!q) return contacts;
    return contacts.filter(
      (c) =>
        c.name.toLowerCase().includes(q) ||
        c.identifier.toLowerCase().includes(q) ||
        c.phone.toLowerCase().includes(q) ||
        (c.chat_id || "").toLowerCase().includes(q),
    );
  }, [contacts, search]);

  const selectedContacts = useMemo(
    () => contacts.filter((c) => selectedIds.includes(c.id)),
    [contacts, selectedIds],
  );

  const setTargetMode = (mode: ReminderTargetMode) => {
    setForm((prev) => ({
      ...prev,
      target_mode: mode,
      id_contact: mode === "all" ? 0 : prev.id_contact,
      id_contacts: mode === "all" ? [] : prev.id_contacts ?? [],
    }));
  };

  const selectOneContact = (contact: Contact) => {
    setForm((prev) => ({
      ...prev,
      target_mode: "one",
      id_contact: contact.id,
      id_contacts: [contact.id],
    }));
  };

  const toggleManyContact = (contactID: number) => {
    setForm((prev) => {
      const current = prev.id_contacts ?? [];
      const exists = current.includes(contactID);
      const next = exists
        ? current.filter((id) => id !== contactID)
        : [...current, contactID];

      return {
        ...prev,
        target_mode: "many",
        id_contact: next[0] ?? 0,
        id_contacts: next,
      };
    });
  };

  const removeSelected = (contactID: number) => {
    setForm((prev) => {
      const next = (prev.id_contacts ?? []).filter((id) => id !== contactID);
      return {
        ...prev,
        id_contact: next[0] ?? 0,
        id_contacts: next,
      };
    });
  };

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    const { name, value } = e.target;
    setForm((prev) => ({
      ...prev,
      [name]: ["jumlah_pengulangan", "interval_hari"].includes(name)
        ? value === ""
          ? ""
          : Number(value)
        : value,
    }));
  };

  const handleTypeChange = async (id: number) => {
    setType(id);
    if (!id) return;

    if (cache[id]) {
      setForm((prev) => ({ ...prev, pesan_reminder: cache[id] }));
      return;
    }

    try {
      const res = await TemplateMessageService.getByType(id);
      const message = res.data?.message ?? "";
      setCache((prev) => ({ ...prev, [id]: message }));
      setForm((prev) => ({ ...prev, pesan_reminder: message }));
    } catch (err) {
      console.error("Gagal ambil template:", err);
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (targetMode === "one" && !form.id_contact) {
      alert("Pilih satu kontak terlebih dahulu");
      return;
    }

    if (targetMode === "many" && selectedIds.length === 0) {
      alert("Pilih minimal satu kontak");
      return;
    }

    if (!form.tanggal_mulai || !form.pesan_reminder) {
      alert("Tanggal dan pesan wajib diisi");
      return;
    }

    onSubmit({
      ...form,
      target_mode: targetMode,
      id_contact: targetMode === "one" ? form.id_contact : 0,
      id_contacts: targetMode === "many" ? selectedIds : [],
      jumlah_pengulangan: Number(form.jumlah_pengulangan || 1),
      interval_hari: Number(form.interval_hari || 1),
      type: Number(type),
    });
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-6 text-slate-900">
      <div className="macbook-panel rounded-3xl bg-gradient-to-br from-white via-blue-50/70 to-violet-50/60 p-5">
        <p className="text-xs font-black uppercase tracking-[0.22em] text-blue-600">
          Reminder Composer
        </p>
        <h2 className="mt-2 text-2xl font-black tracking-tight text-slate-950">
          {initialData ? "Edit Reminder" : "Tambah Reminder Baru"}
        </h2>
        <p className="mt-1 text-sm text-slate-500">
          Pilih contact dengan tampilan yang lebih jelas, lalu tentukan template,
          jadwal, dan pengulangan pesan.
        </p>
      </div>

      <section className="macbook-panel rounded-3xl p-5">
        <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
          <div>
            <label className="text-sm font-bold text-slate-800">Target Contact</label>
            <p className="text-xs text-slate-500">
              Total contact termuat: {contacts.length.toLocaleString("id-ID")}
            </p>
          </div>
          <div className="grid grid-cols-3 gap-2 rounded-2xl border border-slate-200 bg-white/80 p-1">
            {[
              { value: "one", label: "Satu contact", icon: UserRound },
              { value: "many", label: "Multi contact", icon: UsersRound },
              { value: "all", label: "Semua contact", icon: Globe2 },
            ].map((item) => {
              const Icon = item.icon;
              const active = targetMode === item.value;
              return (
                <button
                  key={item.value}
                  type="button"
                  title={item.label}
                  aria-label={item.label}
                  onClick={() => setTargetMode(item.value as ReminderTargetMode)}
                  className={`macbook-segment-button ${active ? "macbook-segment-button-active" : ""}`}
                >
                  <Icon size={16} />
                  <span className="sr-only">{item.label}</span>
                </button>
              );
            })}
          </div>
        </div>

        {targetMode !== "all" && (
          <div className="mt-5 grid gap-4 lg:grid-cols-[1fr_0.85fr]">
            <div className="rounded-2xl border border-slate-200 bg-slate-50/70 p-3">
              <div className="relative">
                <Search className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-slate-400" size={18} />
                <input
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  placeholder="Cari nama, NIK/identifier, nomor HP, atau chat ID"
                  className="premium-input py-3 pl-10 pr-4 text-sm"
                />
              </div>

              <div className="mt-3 max-h-72 space-y-2 overflow-auto pr-1">
                {loadingContacts ? (
                  <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-4 text-center text-sm text-slate-500">
                    Memuat contact...
                  </div>
                ) : filteredContacts.length === 0 ? (
                  <div className="rounded-2xl border border-dashed border-slate-300 bg-white p-4 text-center text-sm text-slate-500">
                    Contact tidak ditemukan.
                  </div>
                ) : (
                  filteredContacts.map((c) => {
                    const checked = selectedIds.includes(c.id);
                    return (
                      <button
                        key={c.id}
                        type="button"
                        onClick={() =>
                          targetMode === "one"
                            ? selectOneContact(c)
                            : toggleManyContact(c.id)
                        }
                        className={`flex w-full items-center gap-3 rounded-2xl border p-3 text-left transition ${
                          checked
                            ? "border-blue-300 bg-blue-50 shadow-sm"
                            : "border-slate-200 bg-white hover:border-blue-200 hover:bg-blue-50/40"
                        }`}
                      >
                        <div
                          className={`flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl ${
                            checked ? "bg-blue-600 text-white" : "bg-slate-100 text-slate-500"
                          }`}
                        >
                          {checked ? <Check size={18} /> : <UserRound size={18} />}
                        </div>
                        <div className="min-w-0 flex-1">
                          <p className="truncate text-sm font-black text-slate-900">{c.name}</p>
                          <p className="truncate text-xs text-slate-500">{c.identifier}</p>
                          <div className="mt-1 flex flex-wrap gap-1.5 text-[0.68rem] font-semibold text-slate-500">
                            <span className="rounded-full bg-slate-100 px-2 py-0.5">WA {c.phone || "-"}</span>
                            <span className="rounded-full bg-slate-100 px-2 py-0.5">TG {c.chat_id || "-"}</span>
                          </div>
                        </div>
                      </button>
                    );
                  })
                )}
              </div>
            </div>

            <div className="rounded-2xl border border-slate-200 bg-white p-4">
              <div className="flex items-center justify-between gap-3">
                <div>
                  <p className="text-xs font-black uppercase tracking-[0.18em] text-slate-400">Selected</p>
                  <h3 className="text-lg font-black text-slate-950">
                    {selectedContacts.length} Contact
                  </h3>
                </div>
                <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-blue-600 text-white">
                  <Users size={19} />
                </div>
              </div>

              <div className="mt-4 max-h-64 space-y-2 overflow-auto">
                {selectedContacts.length === 0 ? (
                  <div className="rounded-2xl border border-dashed border-slate-300 bg-slate-50 p-4 text-sm text-slate-500">
                    Belum ada contact dipilih. Pilih dari daftar di sebelah kiri.
                  </div>
                ) : (
                  selectedContacts.map((c) => (
                    <div key={c.id} className="flex items-center gap-3 rounded-2xl bg-slate-50 p-3">
                      <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-blue-600 text-sm font-black text-white">
                        {c.name.slice(0, 1).toUpperCase()}
                      </div>
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-sm font-bold text-slate-900">{c.name}</p>
                        <p className="truncate text-xs text-slate-500">{c.phone}</p>
                      </div>
                      {targetMode === "many" && (
                        <button
                          type="button"
                          onClick={() => removeSelected(c.id)}
                          className="rounded-lg p-1.5 text-slate-400 hover:bg-white hover:text-rose-600"
                          aria-label={`Hapus ${c.name}`}
                        >
                          <X size={15} />
                        </button>
                      )}
                    </div>
                  ))
                )}
              </div>
            </div>
          </div>
        )}

        {targetMode === "all" && (
          <div className="mt-5 rounded-2xl border border-blue-200 bg-blue-50 px-4 py-4 text-sm text-blue-800">
            Reminder akan dibuat untuk semua contact aktif milik instansi login.
            Gunakan mode ini untuk broadcast terjadwal massal.
          </div>
        )}
      </section>

      <div className="grid gap-4 lg:grid-cols-[0.9fr_1.1fr]">
        <div className="space-y-2">
          <SearchableSelect
            label="Pilih Template"
            value={type}
            onChange={(value) => handleTypeChange(Number(value || 0))}
            options={jenisTemplates.map((template) => ({
              value: template.id,
              label: template.nama_template,
              description: "Template pesan akan otomatis mengisi isi reminder.",
            }))}
            placeholder="Cari dan pilih template"
            searchPlaceholder="Cari template..."
            emptyText="Template tidak ditemukan"
          />
        </div>

        <div className="grid gap-4 md:grid-cols-3">
          <div className="space-y-2">
            <label className="text-sm font-bold text-slate-700">Tanggal Mulai</label>
            <HydrationSafeInput
              type="date"
              name="tanggal_mulai"
              value={form.tanggal_mulai}
              onChange={handleChange}
              className="premium-input px-3 py-3 text-sm"
              aria-label="Tanggal mulai reminder"
            />
          </div>

          <div className="space-y-2">
            <label className="text-sm font-bold text-slate-700">Pengulangan</label>
            <input
              type="number"
              min={1}
              name="jumlah_pengulangan"
              value={form.jumlah_pengulangan}
              onChange={handleChange}
              className="premium-input px-3 py-3 text-sm"
            />
          </div>

          <div className="space-y-2">
            <label className="text-sm font-bold text-slate-700">Interval Hari</label>
            <input
              type="number"
              min={1}
              name="interval_hari"
              value={form.interval_hari}
              onChange={handleChange}
              className="premium-input px-3 py-3 text-sm"
            />
          </div>
        </div>
      </div>

      <div className="space-y-2">
        <label className="text-sm font-bold text-slate-700">Pesan Reminder</label>
        <textarea
          name="pesan_reminder"
          value={form.pesan_reminder}
          onChange={handleChange}
          rows={8}
          placeholder="Isi pesan reminder..."
          className="premium-input resize-none px-4 py-3 text-sm"
        />
      </div>

      <div className="flex justify-end border-t border-slate-100 pt-4">
        <IconButton type="submit" label="Simpan reminder" icon={<Save size={18} />} variant="primary" />
      </div>
    </form>
  );
}

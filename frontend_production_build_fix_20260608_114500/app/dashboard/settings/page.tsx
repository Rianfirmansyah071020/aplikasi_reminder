"use client";

import { useCallback, useEffect, useState } from "react";
import Swal from "sweetalert2";
import PageHeader from "@/components/ui/PageHeader";
import IconButton from "@/components/ui/IconButton";
import DataDetailModal from "@/components/ui/DataDetailModal";
import SearchableSelect from "@/components/ui/SearchableSelect";
import FilterJumlahData from "@/components/filter/FilterJumlahData";
import {
  DataTableShell,
  EmptyTableRow,
  LoadingTableRow,
  Pagination,
} from "@/components/ui/DataTable";
import {
  REALTIME_CONFIG_UPDATED_EVENT,
  useDatabaseRealtime,
} from "@/hooks/useDatabaseRealtime";
import HydrationSafeInput from "@/components/ui/HydrationSafeInput";
import { SettingsService } from "@/services/settings.service";
import type { AppSetting, RuntimeSettings } from "@/types/settings";
import { Eye, Pencil, RefreshCcw, Save, TimerReset, Wifi } from "lucide-react";

type SettingForm = {
  setting_key: string;
  setting_value: string;
  value_text: string;
  use_tenant_scope: boolean;
};

const quickTemplates = [
  {
    key: "realtime",
    title: "Realtime Refresh Frontend",
    value: JSON.stringify(
      {
        enabled: true,
        mode: "instant",
        transport: "sse",
        debounce_ms: 0,
        fallback_polling_ms: 60000,
        coalesce_while_fetching: true,
        single_connection_per_tab: true,
        preflight_enabled: true,
        manual_reconnect: true,
        reconnect_min_ms: 2000,
        reconnect_max_ms: 60000,
      },
      null,
      2,
    ),
    description:
      "Metode realtime efektif: satu koneksi SSE per tab, preflight auth sebelum stream, reconnect manual bertahap, dan fallback polling hanya saat koneksi SSE putus.",
  },
  {
    key: "send_window",
    title: "Jam Kirim Reminder",
    value: JSON.stringify(
      { start: "06:30", end: "21:00", timezone: "Asia/Jakarta" },
      null,
      2,
    ),
    description: "Mengatur window pengiriman worker reminder.",
  },
  {
    key: "rate_limit",
    title: "Rate Limit Worker",
    value: JSON.stringify(
      { whatsapp_per_second: 1, telegram_per_second: 3, batch_size: 100 },
      null,
      2,
    ),
    description:
      "Mengatur jumlah pengiriman per detik dan ukuran batch pending reminder.",
  },
  {
    key: "app_mode",
    title: "Mode Aplikasi",
    value: JSON.stringify(
      {
        mode: "normal",
        message:
          "Aplikasi sedang maintenance. Silakan coba kembali beberapa saat lagi.",
        allow_login: true,
        allow_write: true,
      },
      null,
      2,
    ),
    description:
      "Mode normal, maintenance, atau read_only. Middleware backend membaca konfigurasi ini.",
  },
  {
    key: "storage",
    title: "Storage Upload",
    value: JSON.stringify(
      {
        provider: "local",
        base_path: "./storage",
        public_base_url: "/storage",
        max_file_size_mb: 5,
        allowed_extensions: [".jpg", ".jpeg", ".png", ".pdf", ".webp"],
      },
      null,
      2,
    ),
    description:
      "Provider local/path/drive untuk upload bukti pembayaran dan file lain.",
  },
  {
    key: "billing_policy",
    title: "Kebijakan Tagihan",
    value: JSON.stringify(
      { grace_days: 3, expire_check_enabled: true, block_when_expired: true },
      null,
      2,
    ),
    description:
      "Mengatur masa tenggang dan pemblokiran akses saat langganan berakhir.",
  },
  {
    key: "reminder_policy",
    title: "Generate Reminder Otomatis",
    value: JSON.stringify(
      { auto_generate_count: 1, default_interval_days: 1, max_retry: 3 },
      null,
      2,
    ),
    description:
      "Jumlah reminder otomatis, interval default, dan batas retry worker.",
  },
  {
    key: "app_contact",
    title: "Nomor WhatsApp Aplikasi",
    value: JSON.stringify(
      {
        whatsapp_number: "6280000000000",
        whatsapp_message:
          "Halo Admin, saya ingin bertanya tentang langganan aplikasi.",
      },
      null,
      2,
    ),
    description: "Nomor WA resmi aplikasi, terpisah dari nomor WA instansi.",
  },
];

export default function SettingPage() {
  const [settings, setSettings] = useState<AppSetting[]>([]);
  const [runtime, setRuntime] = useState<RuntimeSettings | null>(null);
  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [detailData, setDetailData] = useState<AppSetting | null>(null);
  const [form, setForm] = useState<SettingForm>({
    setting_key: quickTemplates[0].key,
    setting_value: quickTemplates[0].value,
    value_text: quickTemplates[0].description,
    use_tenant_scope: false,
  });

  useEffect(() => {
    const timer = window.setTimeout(() => setDebouncedSearch(search), 300);
    return () => window.clearTimeout(timer);
  }, [search]);

  useEffect(() => {
    setPage(1);
  }, [debouncedSearch, limit]);

  const loadData = useCallback(async () => {
    try {
      setLoading(true);
      const [listRes, runtimeRes] = await Promise.all([
        SettingsService.getAll({ page, limit, search: debouncedSearch }),
        SettingsService.runtime(),
      ]);
      setSettings(listRes.data ?? []);
      setTotal(listRes.meta?.total ?? 0);
      setTotalPage(listRes.meta?.total_page ?? listRes.meta?.pages ?? 1);
      setRuntime(runtimeRes);
    } catch (error) {
      console.error(error);
      Swal.fire("Gagal", "Gagal memuat konfigurasi", "error");
    } finally {
      setLoading(false);
    }
  }, [page, limit, debouncedSearch]);

  useEffect(() => {
    loadData();
  }, [loadData]);

  useDatabaseRealtime(() => loadData(), { modules: ["settings"] });

  const applyTemplate = (key: string) => {
    const template = quickTemplates.find((item) => item.key === key);
    if (!template) return;
    setForm({
      setting_key: template.key,
      setting_value: template.value,
      value_text: template.description,
      use_tenant_scope: false,
    });
  };

  const editSetting = (item: AppSetting) => {
    setForm({
      setting_key: item.setting_key,
      setting_value: prettyJson(item.setting_value),
      value_text: item.value_text || "",
      use_tenant_scope: Boolean(item.instansi_id),
    });
    window.scrollTo({ top: 0, behavior: "smooth" });
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.setting_key.trim()) {
      Swal.fire("Lengkapi data", "Setting key wajib diisi", "warning");
      return;
    }

    try {
      JSON.parse(form.setting_value || "{}");
    } catch {
      Swal.fire(
        "JSON tidak valid",
        "Perbaiki format setting_value terlebih dahulu",
        "warning",
      );
      return;
    }

    try {
      setSaving(true);
      await SettingsService.upsert({
        setting_key: form.setting_key.trim(),
        setting_value: form.setting_value || "{}",
        value_text: form.value_text,
        use_tenant_scope: form.use_tenant_scope,
      });
      if (
        form.setting_key.trim() === "realtime" &&
        typeof window !== "undefined"
      ) {
        window.dispatchEvent(
          new CustomEvent(REALTIME_CONFIG_UPDATED_EVENT, {
            detail: JSON.parse(form.setting_value || "{}"),
          }),
        );
      }
      Swal.fire("Berhasil", "Konfigurasi berhasil disimpan", "success");
      await loadData();
    } catch (error) {
      const message =
        error instanceof Error ? error.message : "Gagal menyimpan konfigurasi";
      Swal.fire("Gagal", message, "error");
    } finally {
      setSaving(false);
    }
  };

  return (
    <main className="premium-page space-y-6">
      <PageHeader
        title="Konfigurasi Aplikasi"
        subtitle="Kelola runtime settings untuk realtime, worker, storage, billing, subscription, dan mode aplikasi tanpa deploy ulang."
        actions={
          <IconButton
            label="Muat ulang konfigurasi"
            icon={
              <RefreshCcw size={17} className={loading ? "animate-spin" : ""} />
            }
            onClick={loadData}
            disabled={loading}
            variant="secondary"
          />
        }
      />

      <section className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
        <RuntimeCard label="Mode" value={runtime?.AppMode || "normal"} />
        <RuntimeCard
          label="Allow Write"
          value={runtime?.AllowWrite === false ? "Tidak" : "Ya"}
        />
        <RuntimeCard
          label="Grace Tagihan"
          value={`${runtime?.BillingGraceDays ?? 3} hari`}
        />
        <RuntimeCard
          label="Generate Reminder"
          value={`${runtime?.ReminderAutoGenerateCount ?? 1} data`}
        />
        <RuntimeCard
          label="Storage"
          value={runtime?.StorageProvider || "local"}
        />
        <RuntimeCard
          label="Base Path"
          value={runtime?.StorageBasePath || "./storage"}
        />
        <RuntimeCard
          label="WA Aplikasi"
          value={runtime?.AppWhatsappNumber || "-"}
        />
        <RuntimeCard
          label="Batch Worker"
          value={String(runtime?.BatchSize ?? 100)}
        />
        <RuntimeCard
          label="Realtime"
          value={runtime?.RealtimeEnabled === false ? "Nonaktif" : "Aktif"}
        />
        <RuntimeCard
          label="Mode Realtime"
          value={runtime?.RealtimeMode === "debounce" ? "Debounce" : "Instant SSE"}
        />
        <RuntimeCard
          label="Delay Realtime"
          value={formatRealtimeMs(runtime?.RealtimeDebounceMs ?? 0)}
        />
        <RuntimeCard
          label="Fallback Polling"
          value={formatRealtimeMs(runtime?.RealtimeFallbackPollingMs ?? 60000, "Nonaktif")}
        />
        <RuntimeCard
          label="Koneksi Stream"
          value={runtime?.RealtimeSingleConnectionPerTab === false ? "Multi" : "1/tab"}
        />
        <RuntimeCard
          label="Reconnect"
          value={runtime?.RealtimeManualReconnect === false ? "Browser" : "Manual backoff"}
        />
      </section>

      <section className="premium-card rounded-[1.5rem] p-5">
        <div className="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div className="flex items-start gap-3">
            <div className="grid h-12 w-12 shrink-0 place-items-center rounded-2xl border border-sky-100 bg-sky-50 text-sky-600 shadow-sm">
              <Wifi size={22} />
            </div>
            <div>
              <h2 className="text-lg font-black text-slate-950">
                Waktu Update Data Realtime
              </h2>
              <p className="mt-1 max-w-3xl text-sm leading-6 text-slate-600">
                Saat koneksi SSE berhasil, data akan direfresh setelah event
                database diterima. Frontend memakai satu koneksi stream per tab,
                melakukan preflight sesi sebelum membuka stream, dan memakai
                reconnect bertahap agar tidak spam request. Mode saat ini:{" "}
                <b className="text-slate-900">
                  {runtime?.RealtimeMode === "debounce" ? "Debounce" : "Instant SSE"}
                </b>
                , delay refresh:{" "}
                <b className="text-slate-900">
                  {formatRealtimeMs(runtime?.RealtimeDebounceMs ?? 0)}
                </b>
                . Jika realtime error/disconnected, frontend menutup stream yang
                gagal lalu mencoba koneksi ulang bertahap sampai {formatRealtimeMs(runtime?.RealtimeReconnectMaxMs ?? 60000)}.
                Fallback polling hanya berjalan setiap{" "}
                <b className="text-slate-900">
                  {formatRealtimeMs(
                    runtime?.RealtimeFallbackPollingMs ?? 60000,
                    "Nonaktif",
                  )}
                </b>
                .
              </p>
            </div>
          </div>
          <IconButton
            label="Edit konfigurasi realtime"
            icon={<TimerReset size={18} />}
            onClick={() => applyTemplate("realtime")}
            variant="secondary"
          />
        </div>
      </section>

      <section className="grid grid-cols-1 gap-5 xl:grid-cols-[0.85fr_1.15fr]">
        <form
          onSubmit={handleSubmit}
          className="premium-card rounded-[1.5rem] p-5 space-y-4"
        >
          <div>
            <h2 className="text-lg font-black text-slate-950">
              Form Konfigurasi
            </h2>
            <p className="text-sm text-slate-500">
              Nilai wajib berupa JSON valid. Gunakan template agar struktur
              konsisten.
            </p>
          </div>

          <SearchableSelect
            label="Template Konfigurasi"
            value={form.setting_key}
            onChange={(value) => applyTemplate(String(value))}
            options={[
              ...quickTemplates.map((item) => ({
                value: item.key,
                label: item.title,
                description: item.key,
              })),
              ...(!quickTemplates.some(
                (item) => item.key === form.setting_key,
              ) && form.setting_key
                ? [
                    {
                      value: form.setting_key,
                      label: form.setting_key,
                      description: "Custom setting key",
                    },
                  ]
                : []),
            ]}
            placeholder="Cari template setting"
            searchPlaceholder="Cari app_mode, storage, billing..."
            allowClear={false}
          />

          <label className="block space-y-1 text-sm font-bold text-slate-700">
            <span>Setting Key</span>
            <HydrationSafeInput
              value={form.setting_key}
              onChange={(e) =>
                setForm((prev) => ({ ...prev, setting_key: e.target.value }))
              }
              placeholder="setting_key"
              className="input-premium w-full"
            />
          </label>

          <label className="block space-y-1 text-sm font-bold text-slate-700">
            <span>Setting Value JSON</span>
            <textarea
              value={form.setting_value}
              onChange={(e) =>
                setForm((prev) => ({ ...prev, setting_value: e.target.value }))
              }
              rows={12}
              spellCheck={false}
              className="input-premium w-full font-mono"
            />
          </label>

          <label className="block space-y-1 text-sm font-bold text-slate-700">
            <span>Deskripsi</span>
            <textarea
              value={form.value_text}
              onChange={(e) =>
                setForm((prev) => ({ ...prev, value_text: e.target.value }))
              }
              placeholder="Deskripsi konfigurasi"
              rows={3}
              className="input-premium w-full"
            />
          </label>

          <label className="flex items-center gap-2 text-sm font-semibold text-slate-700">
            <input
              type="checkbox"
              checked={form.use_tenant_scope}
              onChange={(e) =>
                setForm((prev) => ({
                  ...prev,
                  use_tenant_scope: e.target.checked,
                }))
              }
            />
            Simpan khusus instansi login
          </label>

          <div className="flex justify-end border-t border-slate-100 pt-4">
            <IconButton
              type="submit"
              label={saving ? "Menyimpan konfigurasi" : "Simpan konfigurasi"}
              icon={
                <Save size={18} className={saving ? "animate-pulse" : ""} />
              }
              disabled={saving}
              variant="primary"
            />
          </div>
        </form>

        <DataTableShell
          title="Daftar Konfigurasi"
          subtitle="Data global dan tenant setting ditampilkan dengan live search, limit, pagination, dan auto-refresh realtime."
          toolbar={
            <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row">
              <HydrationSafeInput
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder="Cari setting..."
                className="input-premium w-full sm:w-72"
              />
              <FilterJumlahData value={limit} onChange={setLimit} />
            </div>
          }
          footer={
            <Pagination
              page={page}
              totalPage={totalPage}
              total={total}
              limit={limit}
              onChange={setPage}
            />
          }
        >
          <table>
            <thead>
              <tr>
                <th>Scope</th>
                <th>Key</th>
                <th>Value</th>
                <th>Deskripsi</th>
                <th className="text-right">Aksi</th>
              </tr>
            </thead>
            <tbody>
              {loading ? (
                <LoadingTableRow colSpan={5} />
              ) : settings.length === 0 ? (
                <EmptyTableRow colSpan={5} message="Belum ada konfigurasi" />
              ) : (
                settings.map((item) => (
                  <tr key={item.id}>
                    <td>
                      {item.instansi_id
                        ? `Instansi #${item.instansi_id}`
                        : "Global"}
                    </td>
                    <td className="font-mono text-xs font-bold text-slate-900">
                      {item.setting_key}
                    </td>
                    <td className="datatable-cell-wrap">
                      <pre className="max-h-40 overflow-auto whitespace-pre-wrap break-words rounded-xl bg-slate-50 p-2 text-xs text-slate-700">
                        {prettyJson(item.setting_value)}
                      </pre>
                    </td>
                    <td className="datatable-cell-wrap text-slate-600">
                      {item.value_text || "-"}
                    </td>
                    <td className="text-right">
                      <div className="flex justify-end gap-2">
                        <IconButton
                          label="Detail setting"
                          icon={<Eye size={16} />}
                          onClick={() => setDetailData(item)}
                          variant="ghost"
                        />
                        <IconButton
                          label="Edit setting"
                          icon={<Pencil size={16} />}
                          onClick={() => editSetting(item)}
                          variant="warning"
                        />
                      </div>
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </DataTableShell>
        <DataDetailModal
          open={!!detailData}
          title="Detail Setting"
          raw={detailData}
          onClose={() => setDetailData(null)}
        />
      </section>
    </main>
  );
}

function RuntimeCard({ label, value }: { label: string; value: string }) {
  return (
    <div className="premium-card min-w-0 rounded-[1.25rem] p-5">
      <div className="text-xs font-black uppercase tracking-wide text-slate-500">
        {label}
      </div>
      <div className="mt-1 break-words text-lg font-black text-slate-950">
        {value}
      </div>
    </div>
  );
}

function formatRealtimeMs(value: number, zeroLabel = "Langsung") {
  if (!Number.isFinite(value)) return "-";
  if (value <= 0) return zeroLabel;
  if (value < 1000) return `${value} ms`;
  const seconds = value / 1000;
  if (seconds < 60)
    return `${Number.isInteger(seconds) ? seconds : seconds.toFixed(1)} detik`;
  const minutes = seconds / 60;
  return `${Number.isInteger(minutes) ? minutes : minutes.toFixed(1)} menit`;
}

function prettyJson(value: string) {
  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value || "{}";
  }
}

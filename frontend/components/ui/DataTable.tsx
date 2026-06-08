import { ReactNode } from "react";
import clsx from "clsx";
import HydrationSafeInput from "@/components/ui/HydrationSafeInput";

type ShellProps = {
  children: ReactNode;
  title?: string;
  subtitle?: string;
  toolbar?: ReactNode;
  footer?: ReactNode;
  className?: string;
};

export function DataTableShell({ title, subtitle, toolbar, footer, children, className }: ShellProps) {
  return (
    <section className={clsx("datatable-shell", className)}>
      {(title || subtitle || toolbar) && (
        <div className="datatable-toolbar">
          <div>
            {title ? <h2 className="text-base font-bold text-slate-900">{title}</h2> : null}
            {subtitle ? <p className="text-sm text-slate-500">{subtitle}</p> : null}
          </div>
          {toolbar ? <div className="flex flex-wrap items-center gap-2">{toolbar}</div> : null}
        </div>
      )}
      <div className="datatable-scroll">{children}</div>
      {footer ? <div className="datatable-footer">{footer}</div> : null}
    </section>
  );
}

export function DataTableToolbar({ children, className }: { children: ReactNode; className?: string }) {
  return <div className={clsx("flex flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center", className)}>{children}</div>;
}

export function DataTableSearch({ value, onChange, placeholder = "Cari data..." }: { value: string; onChange: (value: string) => void; placeholder?: string }) {
  return <HydrationSafeInput className="input-premium w-full sm:w-72" value={value} placeholder={placeholder} onChange={(event) => onChange(event.target.value)} aria-label={placeholder} />;
}

export function DataTableLimit({ value, onChange, options = [10, 25, 50, 100] }: { value: number; onChange: (value: number) => void; options?: number[] }) {
  return (
    <select className="input-premium w-full sm:w-28" value={value} onChange={(event) => onChange(Number(event.target.value))}>
      {options.map((item) => (
        <option key={item} value={item}>
          {item}/page
        </option>
      ))}
    </select>
  );
}

export function DataTableFilter({ value, onChange, options, placeholder = "Semua" }: { value: string; onChange: (value: string) => void; options: { label: string; value: string }[]; placeholder?: string }) {
  return (
    <select className="input-premium w-full sm:w-44" value={value} onChange={(event) => onChange(event.target.value)}>
      <option value="">{placeholder}</option>
      {options.map((item) => (
        <option key={item.value} value={item.value}>
          {item.label}
        </option>
      ))}
    </select>
  );
}

export function DataTableColumnHeader({ label, sortKey, sortBy, sortDir, onSort }: { label: string; sortKey?: string; sortBy?: string; sortDir?: "asc" | "desc" | string; onSort?: (key: string) => void }) {
  const active = sortKey && sortBy === sortKey;
  return (
    <button type="button" className={clsx("inline-flex items-center gap-1 font-inherit uppercase", sortKey && "hover:text-blue-600")} onClick={() => sortKey && onSort?.(sortKey)}>
      {label}
      {sortKey ? <span className="text-[0.65rem] opacity-70">{active ? (sortDir === "asc" ? "↑" : "↓") : "↕"}</span> : null}
    </button>
  );
}

export function EmptyTableRow({ colSpan, message = "Tidak ada data" }: { colSpan: number; message?: string }) {
  return (
    <tr>
      <td colSpan={colSpan} className="px-4 py-12 text-center text-sm text-slate-400">
        <div className="mx-auto flex max-w-sm flex-col items-center gap-2">
          <div className="h-12 w-12 rounded-2xl border border-dashed border-slate-300 bg-slate-50" />
          <span>{message}</span>
        </div>
      </td>
    </tr>
  );
}

export function LoadingTableRow({ colSpan }: { colSpan: number }) {
  return <DataTableLoading colSpan={colSpan} />;
}

export function DataTableLoading({ colSpan, message = "Memuat data..." }: { colSpan: number; message?: string }) {
  return (
    <tr>
      <td colSpan={colSpan} className="px-4 py-12 text-center text-sm text-slate-400">
        <div className="mx-auto flex max-w-sm flex-col gap-3">
          <div className="mx-auto h-3 w-44 animate-pulse rounded-full bg-slate-200" />
          <div className="mx-auto h-3 w-32 animate-pulse rounded-full bg-slate-100" />
          <span>{message}</span>
        </div>
      </td>
    </tr>
  );
}

export function DataTableError({ colSpan, message = "Data gagal dimuat" }: { colSpan: number; message?: string }) {
  return (
    <tr>
      <td colSpan={colSpan} className="px-4 py-12 text-center text-sm text-rose-500">
        {message}
      </td>
    </tr>
  );
}

export function DataTableEmptyState({ title = "Belum ada data", description = "Tambahkan data pertama untuk mulai menggunakan fitur ini." }: { title?: string; description?: string }) {
  return (
    <div className="rounded-2xl border border-dashed border-slate-300 bg-slate-50 p-6 text-center/60">
      <p className="font-bold text-slate-700">{title}</p>
      <p className="mt-1 text-sm text-slate-500">{description}</p>
    </div>
  );
}

export function StatusBadge({ status }: { status: string | number | boolean }) {
  const raw = String(status).toLowerCase();
  const label = raw === "1" || raw === "true" || raw === "active" ? "Aktif" : raw === "0" || raw === "false" ? "Nonaktif" : raw;
  const tone = raw === "1" || raw === "true" || raw === "active" || raw === "send" || raw === "sent" || raw === "verified" ? "success" : raw === "pending" || raw === "processing" || raw === "partial" || raw === "past_due" ? "warning" : raw === "cancelled" || raw === "failed" || raw === "rejected" || raw === "0" || raw === "false" ? "danger" : "neutral";
  return <span className={clsx("status-badge", `status-badge-${tone}`)}>{label}</span>;
}

export function ActionButtonGroup({ children }: { children: ReactNode }) {
  return <div className="flex flex-nowrap items-center justify-end gap-2 whitespace-nowrap">{children}</div>;
}

export function Pagination({
  page,
  totalPage,
  total,
  limit,
  onChange,
}: {
  page: number;
  totalPage: number;
  total: number;
  limit: number;
  onChange: (page: number) => void;
}) {
  const safeTotalPage = Math.max(1, totalPage || 1);
  const start = total === 0 ? 0 : (page - 1) * limit + 1;
  const end = Math.min(total, page * limit);
  const pages = Array.from({ length: Math.min(5, safeTotalPage) }, (_, idx) => {
    const left = Math.max(1, Math.min(page - 2, safeTotalPage - 4));
    return left + idx;
  }).filter((value) => value <= safeTotalPage);

  return (
    <div className="flex flex-col gap-3 md:flex-row md:items-center md:justify-between">
      <p className="text-sm text-slate-500">
        Menampilkan <b className="text-slate-800">{start}</b> - <b className="text-slate-800">{end}</b> dari <b className="text-slate-800">{total}</b> data
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <button className="datatable-page-btn icon-only" title="Sebelumnya" aria-label="Sebelumnya" disabled={page <= 1} onClick={() => onChange(page - 1)}>
          ←
        </button>
        {pages.map((item) => (
          <button key={item} className={clsx("datatable-page-btn", item === page && "active")} onClick={() => onChange(item)}>
            {item}
          </button>
        ))}
        <button className="datatable-page-btn icon-only" title="Berikutnya" aria-label="Berikutnya" disabled={page >= safeTotalPage} onClick={() => onChange(page + 1)}>
          →
        </button>
      </div>
    </div>
  );
}

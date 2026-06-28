"use client";

import clsx from "clsx";
import { X } from "lucide-react";
import { ReactNode } from "react";
import IconButton from "@/components/ui/IconButton";

type DetailItem = {
  label: string;
  value: ReactNode;
  wide?: boolean;
  sensitive?: boolean;
};

function formatValue(value: ReactNode, sensitive?: boolean) {
  if (sensitive && typeof value === "string" && value.length > 10) {
    return `${value.slice(0, 6)}••••${value.slice(-4)}`;
  }
  if (value === null || value === undefined || value === "") return "-";
  return value;
}

export default function DataDetailModal({
  open,
  title = "Detail Data",
  subtitle,
  items,
  raw,
  onClose,
}: {
  open: boolean;
  title?: string;
  subtitle?: string;
  items?: DetailItem[];
  raw?: object | null;
  onClose: () => void;
}) {
  if (!open) return null;

  const rows: DetailItem[] =
    items && items.length > 0
      ? items
      : Object.entries((raw ?? {}) as Record<string, unknown>).map(([key, value]) => ({
          label: key.replace(/_/g, " "),
          value: typeof value === "object" && value !== null ? JSON.stringify(value, null, 2) : String(value ?? "-"),
          wide: typeof value === "object",
        }));

  return (
    <div className="fixed inset-0 z-[70] flex items-center justify-center bg-slate-950/50 p-4 backdrop-blur-sm" role="dialog" aria-modal="true">
      <div className="modal-card max-h-[90vh] w-full max-w-3xl overflow-hidden rounded-[1.5rem] border border-slate-200 bg-white shadow-2xl">
        <div className="flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4">
          <div>
            <h3 className="text-lg font-black text-slate-900">{title}</h3>
            {subtitle ? <p className="text-sm text-slate-500">{subtitle}</p> : null}
          </div>
          <IconButton label="Tutup detail" icon={<X size={18} />} onClick={onClose} variant="ghost" />
        </div>

        <div className="max-h-[68vh] overflow-y-auto p-5">
          <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
            {rows.map((item, index) => (
              <div key={`${item.label}-${index}`} className={clsx("rounded-2xl border border-slate-200 bg-slate-50/80 p-4", item.wide && "md:col-span-2")}>
                <p className="text-[0.68rem] font-black uppercase tracking-[0.16em] text-slate-400">{item.label}</p>
                <div className="mt-2 whitespace-pre-wrap break-words text-sm font-semibold text-slate-800">
                  {formatValue(item.value, item.sensitive)}
                </div>
              </div>
            ))}
          </div>
        </div>

        <div className="flex justify-end border-t border-slate-100 px-5 py-4">
          <IconButton label="Tutup detail" icon={<X size={18} />} onClick={onClose} variant="secondary" />
        </div>
      </div>
    </div>
  );
}

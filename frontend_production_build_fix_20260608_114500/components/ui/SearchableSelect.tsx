"use client";

import { ChevronDown, Check, Search, X } from "lucide-react";
import { useEffect, useMemo, useRef, useState } from "react";

export type SearchableSelectValue = string | number;

export type SearchableSelectOption = {
  value: SearchableSelectValue;
  label: string;
  description?: string;
  badge?: string;
  disabled?: boolean;
};

type Props = {
  label?: string;
  helperText?: string;
  error?: string;
  value?: SearchableSelectValue | null;
  options: SearchableSelectOption[];
  onChange: (value: SearchableSelectValue | "") => void;
  placeholder?: string;
  searchPlaceholder?: string;
  emptyText?: string;
  disabled?: boolean;
  allowClear?: boolean;
  className?: string;
};

export default function SearchableSelect({
  label,
  helperText,
  error,
  value,
  options,
  onChange,
  placeholder = "Pilih data",
  searchPlaceholder = "Cari data...",
  emptyText = "Data tidak ditemukan",
  disabled = false,
  allowClear = true,
  className = "",
}: Props) {
  const wrapperRef = useRef<HTMLDivElement | null>(null);
  const searchRef = useRef<HTMLInputElement | null>(null);
  const [open, setOpen] = useState(false);
  const [keyword, setKeyword] = useState("");

  const selected = useMemo(() => {
    return options.find((item) => String(item.value) === String(value ?? "")) ?? null;
  }, [options, value]);

  const filtered = useMemo(() => {
    const q = keyword.trim().toLowerCase();
    if (!q) return options;
    return options.filter((item) =>
      [item.label, item.description, item.badge, String(item.value)]
        .filter(Boolean)
        .join(" ")
        .toLowerCase()
        .includes(q),
    );
  }, [keyword, options]);

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (!wrapperRef.current?.contains(event.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () => document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  useEffect(() => {
    if (open) {
      setKeyword("");
      window.setTimeout(() => searchRef.current?.focus(), 60);
    }
  }, [open]);

  const choose = (item: SearchableSelectOption) => {
    if (item.disabled) return;
    onChange(item.value);
    setOpen(false);
  };

  return (
    <div ref={wrapperRef} className={`relative ${className}`}>
      {label ? <label className="mb-1 block text-sm font-semibold text-slate-700">{label}</label> : null}
      <button
        type="button"
        disabled={disabled}
        onClick={() => !disabled && setOpen((state) => !state)}
        className={`flex w-full items-center justify-between gap-3 rounded-xl border px-3 py-2.5 text-left text-sm transition focus:outline-none focus:ring-4 ${
          error ? "border-rose-300 focus:ring-rose-100" : "focus:ring-blue-100"
        } ${
          disabled
            ? "cursor-not-allowed border-slate-200 bg-slate-100 text-slate-400"
            : "border-slate-300 bg-white text-slate-900 hover:border-blue-400"
        }`}
      >
        <span className="min-w-0 flex-1">
          <span className={`block truncate ${selected ? "font-semibold text-slate-900" : "text-slate-400"}`}>
            {selected?.label || placeholder}
          </span>
          {selected?.description ? <span className="mt-0.5 block truncate text-xs text-slate-500">{selected.description}</span> : null}
        </span>
        <span className="flex items-center gap-1">
          {allowClear && selected && !disabled ? (
            <span
              role="button"
              tabIndex={0}
              onClick={(event) => {
                event.stopPropagation();
                onChange("");
              }}
              onKeyDown={(event) => {
                if (event.key === "Enter" || event.key === " ") {
                  event.preventDefault();
                  event.stopPropagation();
                  onChange("");
                }
              }}
              className="rounded-lg p-1 text-slate-400 hover:bg-slate-100 hover:text-slate-700"
              aria-label="Bersihkan pilihan"
            >
              <X size={14} />
            </span>
          ) : null}
          <ChevronDown size={17} className={`text-slate-400 transition ${open ? "rotate-180" : ""}`} />
        </span>
      </button>
      {helperText ? <p className="mt-1 text-xs leading-relaxed text-slate-500">{helperText}</p> : null}
      {error ? <p className="mt-1 text-xs font-semibold text-rose-600">{error}</p> : null}

      {open ? (
        <div className="absolute z-50 mt-2 w-full overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-2xl">
          <div className="flex items-center gap-2 border-b border-slate-100 px-3 py-2">
            <Search size={16} className="text-slate-400" />
            <input
              ref={searchRef}
              value={keyword}
              onChange={(event) => setKeyword(event.target.value)}
              placeholder={searchPlaceholder}
              className="w-full bg-transparent py-1.5 text-sm text-slate-900 outline-none placeholder:text-slate-400"
            />
          </div>
          <div className="max-h-64 overflow-y-auto p-2">
            {filtered.length === 0 ? (
              <div className="rounded-xl border border-dashed border-slate-200 bg-slate-50 px-3 py-4 text-center text-sm text-slate-500">
                {emptyText}
              </div>
            ) : (
              filtered.map((item) => {
                const active = String(item.value) === String(value ?? "");
                return (
                  <button
                    key={`${item.value}`}
                    type="button"
                    disabled={item.disabled}
                    onClick={() => choose(item)}
                    className={`flex w-full items-start justify-between gap-3 rounded-xl px-3 py-2.5 text-left transition ${
                      active ? "bg-blue-50 text-blue-900" : "text-slate-700 hover:bg-slate-50"
                    } ${item.disabled ? "cursor-not-allowed opacity-50" : ""}`}
                  >
                    <span className="min-w-0">
                      <span className="block truncate text-sm font-bold">{item.label}</span>
                      {item.description ? <span className="mt-0.5 block truncate text-xs text-slate-500">{item.description}</span> : null}
                      {item.badge ? <span className="mt-1 inline-flex rounded-full bg-slate-100 px-2 py-0.5 text-[0.65rem] font-bold text-slate-500">{item.badge}</span> : null}
                    </span>
                    {active ? <Check size={16} className="mt-0.5 shrink-0 text-blue-600" /> : null}
                  </button>
                );
              })
            )}
          </div>
        </div>
      ) : null}
    </div>
  );
}

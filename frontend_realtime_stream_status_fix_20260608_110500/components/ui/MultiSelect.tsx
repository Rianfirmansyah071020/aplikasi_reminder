"use client";

import { Check, X } from "lucide-react";
import { useMemo, useState } from "react";
import type { SearchableSelectOption, SearchableSelectValue } from "./SearchableSelect";

type Props = {
  label?: string;
  value: SearchableSelectValue[];
  options: SearchableSelectOption[];
  onChange: (value: SearchableSelectValue[]) => void;
  placeholder?: string;
  helperText?: string;
  error?: string;
};

export default function MultiSelect({ label, value, options, onChange, placeholder = "Pilih beberapa data", helperText, error }: Props) {
  const [keyword, setKeyword] = useState("");
  const selected = new Set(value.map(String));
  const filtered = useMemo(() => {
    const q = keyword.trim().toLowerCase();
    if (!q) return options;
    return options.filter((item) => [item.label, item.description, item.badge].filter(Boolean).join(" ").toLowerCase().includes(q));
  }, [keyword, options]);

  const toggle = (item: SearchableSelectOption) => {
    if (item.disabled) return;
    const active = selected.has(String(item.value));
    onChange(active ? value.filter((v) => String(v) !== String(item.value)) : [...value, item.value]);
  };

  return (
    <div className="space-y-2">
      {label ? <label className="block text-sm font-bold text-slate-700">{label}</label> : null}
      <div className="rounded-2xl border border-slate-200 bg-white p-3">
        <div className="mb-3 flex flex-wrap gap-2">
          {value.length === 0 ? <span className="text-sm text-slate-400">{placeholder}</span> : null}
          {options.filter((item) => selected.has(String(item.value))).map((item) => (
            <button key={String(item.value)} type="button" onClick={() => toggle(item)} className="inline-flex items-center gap-1 rounded-full bg-blue-50 px-3 py-1 text-xs font-bold text-blue-700">
              {item.label} <X size={12} />
            </button>
          ))}
        </div>
        <input value={keyword} onChange={(event) => setKeyword(event.target.value)} placeholder="Cari data..." className="input-premium mb-3 w-full" />
        <div className="max-h-56 space-y-1 overflow-y-auto">
          {filtered.map((item) => {
            const active = selected.has(String(item.value));
            return (
              <button key={String(item.value)} type="button" disabled={item.disabled} onClick={() => toggle(item)} className={`flex w-full items-center justify-between rounded-xl px-3 py-2 text-left text-sm ${active ? "bg-blue-50 text-blue-800" : "hover:bg-slate-50"} ${item.disabled ? "cursor-not-allowed opacity-50" : ""}`}>
                <span>
                  <span className="block font-bold">{item.label}</span>
                  {item.description ? <span className="text-xs text-slate-500">{item.description}</span> : null}
                </span>
                {active ? <Check size={16} /> : null}
              </button>
            );
          })}
        </div>
      </div>
      {helperText ? <p className="text-xs text-slate-500">{helperText}</p> : null}
      {error ? <p className="text-xs font-semibold text-rose-600">{error}</p> : null}
    </div>
  );
}

"use client";

import type { ReactNode } from "react";

type Props = {
  label: string;
  required?: boolean;
  helperText?: string;
  error?: string;
  icon?: ReactNode;
  children: ReactNode;
};

export default function FormField({ label, required, helperText, error, icon, children }: Props) {
  return (
    <div className="space-y-1.5">
      <label className="flex items-center gap-2 text-sm font-bold text-slate-700">
        {icon ? <span className="text-blue-600">{icon}</span> : null}
        {label}
        {required ? <span className="text-rose-500">*</span> : null}
      </label>
      {children}
      {helperText ? <p className="text-xs leading-relaxed text-slate-500">{helperText}</p> : null}
      {error ? <p className="text-xs font-semibold text-rose-600">{error}</p> : null}
    </div>
  );
}

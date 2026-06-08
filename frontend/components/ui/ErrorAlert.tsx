"use client";

import { AlertTriangle } from "lucide-react";

type Props = {
  title?: string;
  message?: string;
  requestId?: string;
};

export default function ErrorAlert({ title = "Terjadi kesalahan", message, requestId }: Props) {
  if (!message && !requestId) return null;
  return (
    <div className="flex gap-3 rounded-2xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-700">
      <AlertTriangle className="mt-0.5 shrink-0" size={18} />
      <div>
        <p className="font-black">{title}</p>
        {message ? <p className="mt-1 leading-6">{message}</p> : null}
        {requestId ? <p className="mt-2 text-xs opacity-80">Request ID: {requestId}</p> : null}
      </div>
    </div>
  );
}

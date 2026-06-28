"use client";

import { ReactNode, useEffect } from "react";
import { X } from "lucide-react";

export default function Modal({
  isOpen,
  onClose,
  children,
  title,
  description,
  size = "xl",
  closeOnBackdrop = true,
}: {
  isOpen: boolean;
  onClose: () => void;
  children: ReactNode;
  title?: string;
  description?: string;
  size?: "md" | "lg" | "xl" | "full";
  closeOnBackdrop?: boolean;
}) {
  useEffect(() => {
    if (!isOpen) return;
    const handler = (event: KeyboardEvent) => {
      if (event.key === "Escape") onClose();
    };
    document.addEventListener("keydown", handler);
    return () => document.removeEventListener("keydown", handler);
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  const maxWidth = {
    md: "max-w-2xl",
    lg: "max-w-4xl",
    xl: "max-w-6xl",
    full: "max-w-[96vw]",
  }[size];

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-3 md:p-6" role="dialog" aria-modal="true">
      <button
        type="button"
        aria-label="Tutup modal"
        className="absolute inset-0 bg-slate-950/45 backdrop-blur-sm"
        onClick={() => closeOnBackdrop && onClose()}
      />

      <div className={`modal-card relative max-h-[92vh] w-full ${maxWidth} overflow-hidden rounded-[2rem] border border-white/80 bg-white shadow-2xl`}>
        <div className="flex items-start justify-between gap-4 border-b border-slate-100 px-5 py-4 md:px-6">
          <div>
            {title ? <h2 className="text-lg font-black text-slate-950">{title}</h2> : null}
            {description ? <p className="mt-1 text-sm leading-6 text-slate-500">{description}</p> : null}
          </div>
          <button
            type="button"
            onClick={onClose}
            className="icon-button icon-button-ghost"
            aria-label="Tutup modal"
            title="Tutup modal"
          >
            <X size={18} />
            <span className="sr-only">Tutup modal</span>
            <span className="icon-button-tooltip" role="tooltip">Tutup modal</span>
          </button>
        </div>
        <div className="max-h-[calc(92vh-76px)] overflow-y-auto p-5 md:p-6">{children}</div>
      </div>
    </div>
  );
}

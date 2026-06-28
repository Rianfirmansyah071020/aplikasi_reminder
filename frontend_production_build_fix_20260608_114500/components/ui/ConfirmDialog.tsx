"use client";

import Swal from "sweetalert2";

type ConfirmOptions = {
  title: string;
  text?: string;
  confirmText?: string;
  cancelText?: string;
  danger?: boolean;
};

export async function confirmDialog({ title, text, confirmText = "Ya", cancelText = "Batal", danger = false }: ConfirmOptions) {
  const result = await Swal.fire({
    title,
    text,
    icon: danger ? "warning" : "question",
    showCancelButton: true,
    confirmButtonText: confirmText,
    cancelButtonText: cancelText,
    confirmButtonColor: danger ? "#dc2626" : "#2563eb",
    cancelButtonColor: "#64748b",
  });
  return result.isConfirmed;
}

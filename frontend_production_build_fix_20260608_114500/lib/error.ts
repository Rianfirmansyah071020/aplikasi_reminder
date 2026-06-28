import Swal from "sweetalert2";

export type AppError = Error & {
  status?: number;
  code?: number;
  errors?: unknown;
  requestId?: string;
  path?: string;
};

export function getErrorMessage(error: unknown, fallback = "Terjadi kesalahan. Silakan coba lagi.") {
  if (!error) return fallback;
  if (typeof error === "string") return error;
  if (error instanceof Error && error.message) return error.message;
  if (typeof error === "object" && "message" in error) {
    const message = (error as { message?: unknown }).message;
    if (typeof message === "string" && message.trim()) return message;
  }
  return fallback;
}

export function getErrorDetails(error: unknown) {
  const appError = error as AppError;
  const lines: string[] = [];

  if (appError?.status) lines.push(`HTTP Status: ${appError.status}`);
  if (appError?.requestId) lines.push(`Request ID: ${appError.requestId}`);
  if (appError?.path) lines.push(`Path: ${appError.path}`);

  if (Array.isArray(appError?.errors)) {
    const validationLines = appError.errors
      .map((item: any) => item?.message || item?.field || JSON.stringify(item))
      .filter(Boolean);
    lines.push(...validationLines);
  } else if (typeof appError?.errors === "string") {
    lines.push(appError.errors);
  } else if (appError?.errors) {
    try {
      lines.push(JSON.stringify(appError.errors));
    } catch {
      // ignore non-serializable error payload
    }
  }

  return lines.join("\n");
}

export function notifyError(error: unknown, fallback?: string) {
  const message = getErrorMessage(error, fallback);
  const details = getErrorDetails(error);
  return Swal.fire({
    icon: "error",
    title: "Aksi gagal",
    html: `<div class="text-left"><p>${escapeHtml(message)}</p>${details ? `<pre class="mt-3 max-h-40 overflow-auto rounded-lg bg-slate-100 p-3 text-xs text-slate-700">${escapeHtml(details)}</pre>` : ""}</div>`,
    confirmButtonText: "Mengerti",
  });
}

export function notifySuccess(message: string) {
  return Swal.fire({
    icon: "success",
    title: "Berhasil",
    text: message,
    timer: 1400,
    showConfirmButton: false,
  });
}

function escapeHtml(value: string) {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#039;");
}

export type FieldErrorMap = Record<string, string>;

export function getFieldErrorMap(error: unknown): FieldErrorMap {
  const appError = error as AppError;
  const result: FieldErrorMap = {};
  if (!Array.isArray(appError?.errors)) return result;
  for (const item of appError.errors as Array<{ field?: unknown; message?: unknown }>) {
    if (typeof item?.field === "string" && typeof item?.message === "string") {
      result[item.field] = item.message;
    }
  }
  return result;
}

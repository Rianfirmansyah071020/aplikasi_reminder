import type { AppError } from "./error";

const BASE_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8000";

function buildApiUrl(path: string) {
  if (/^https?:\/\//i.test(path)) return path;
  const base = BASE_URL.replace(/\/+$/, "");
  const cleanPath = path.startsWith("/") ? path : `/${path}`;
  if (base.endsWith("/api") && cleanPath.startsWith("/api/")) {
    return `${base}${cleanPath.slice(4)}`;
  }
  return `${base}${cleanPath}`;
}

export async function safeFetch<T>(
  url: string,
  options: RequestInit = {},
): Promise<T> {
  const headers = new Headers(options.headers || {});
  const isFormData = typeof FormData !== "undefined" && options.body instanceof FormData;
  if (options.body && !isFormData && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const res = await fetch(buildApiUrl(url), {
    ...options,
    headers,
    credentials: "include",
  });

  const text = await res.text();
  const data = text ? safeJsonParse(text) : {};

  if (!res.ok) {
    const error = new Error(
      data?.message || readableHttpMessage(res.status) || text || "Request gagal",
    ) as AppError;
    error.status = res.status;
    error.code = data?.code;
    error.errors = data?.errors;
    error.requestId = data?.request_id;
    error.path = data?.path;
    if (res.status === 401 && typeof window !== "undefined" && !window.location.pathname.startsWith("/login")) {
      window.dispatchEvent(new CustomEvent("auth:expired", { detail: data }));
    }
    throw error;
  }

  return data as T;
}

function safeJsonParse(text: string): any {
  try {
    return JSON.parse(text);
  } catch {
    return { message: text };
  }
}

function readableHttpMessage(status: number) {
  switch (status) {
    case 400:
      return "Permintaan tidak valid. Periksa kembali data yang dikirim.";
    case 401:
      return "Sesi tidak valid atau sudah berakhir. Silakan login ulang.";
    case 403:
      return "Anda tidak memiliki akses untuk menjalankan aksi ini.";
    case 404:
      return "Data tidak ditemukan.";
    case 409:
      return "Data bentrok dengan data yang sudah ada.";
    case 402:
      return "Akses ditolak karena paket langganan tidak aktif atau quota sudah habis.";
    case 423:
      return "Aplikasi sedang mode read-only.";
    case 422:
      return "Validasi gagal. Periksa kembali isian form.";
    case 500:
      return "Server mengalami kendala. Silakan coba lagi.";
    default:
      return "Request gagal.";
  }
}

export function extractData<T = unknown>(payload: any): T {
  return (payload?.data ?? payload) as T;
}

export function normalizeListPayload<T>(payload: any) {
  const root = payload?.data ?? payload;
  const list = Array.isArray(root) ? root : Array.isArray(root?.data) ? root.data : [];
  const meta = root?.meta ?? {
    page: 1,
    limit: Array.isArray(list) ? list.length : 0,
    total: Array.isArray(list) ? list.length : 0,
    pages: 1,
    total_page: 1,
  };
  return { data: list as T[], meta };
}


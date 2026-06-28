import { authService } from "@/services/auth.service";

let sessionCache: any | null = null;
let sessionPromise: Promise<any | null> | null = null;

export const getToken = () => null;
export const getAuthHeader = () => ({});

export function setSession(data: any | null) {
  sessionCache = data;
  if (typeof window !== "undefined") {
    window.dispatchEvent(new CustomEvent("auth:session", { detail: data }));
  }
}

export async function loadSession(force = false) {
  if (!force && sessionCache) return sessionCache;
  if (!force && sessionPromise) return sessionPromise;
  sessionPromise = authService
    .session()
    .then((res) => {
      setSession(res.data ?? null);
      return sessionCache;
    })
    .catch(() => {
      setSession(null);
      return null;
    })
    .finally(() => {
      sessionPromise = null;
    });
  return sessionPromise;
}

export const getUser = () => sessionCache?.user ?? null;
export const getPetugas = () => sessionCache?.petugas ?? null;
export const getInstansi = () => sessionCache?.instansi ?? null;
export const getRole = () => getUser()?.level || null;
export const isAdmin = () => getRole() === "admin";
export const isPetugas = () => getRole() === "petugas";

export const logout = async () => {
  try {
    await authService.logout();
  } finally {
    setSession(null);
    window.location.href = "/login";
  }
};

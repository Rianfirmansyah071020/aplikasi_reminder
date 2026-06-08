import { safeFetch } from "@/lib/api";
import type { OptionItem } from "@/types/api.type";

type OptionQuery = {
  search?: string;
  active_only?: boolean;
  selected_id?: string | number | null;
  available_account?: boolean;
};

function buildQuery(params?: OptionQuery) {
  const query = new URLSearchParams();
  if (params?.search) query.set("search", params.search);
  if (typeof params?.active_only === "boolean") query.set("active_only", params.active_only ? "1" : "0");
  if (params?.selected_id) query.set("selected_id", String(params.selected_id));
  if (typeof params?.available_account === "boolean") query.set("available_account", params.available_account ? "1" : "0");
  const raw = query.toString();
  return raw ? `?${raw}` : "";
}

async function getOptions(path: string, params?: OptionQuery): Promise<OptionItem[]> {
  const res = await safeFetch<{ data: OptionItem[] }>(`/api/options/${path}${buildQuery(params)}`);
  return Array.isArray(res.data) ? res.data : [];
}

export const OptionsService = {
  instansi: (params?: OptionQuery) => getOptions("instansi", params),
  petugas: (params?: OptionQuery) => getOptions("petugas", params),
  akun: (params?: OptionQuery) => getOptions("akun", params),
  contacts: (params?: OptionQuery) => getOptions("contacts", params),
  jenisTemplate: (params?: OptionQuery) => getOptions("jenis-template", params),
  jenisAplikasi: (params?: OptionQuery) => getOptions("jenis-aplikasi", params),
  roles: (params?: OptionQuery) => getOptions("roles", params),
  permissions: (params?: OptionQuery) => getOptions("permissions", params),
  subscriptionPlans: (params?: OptionQuery) => getOptions("subscription-plans", params),
};

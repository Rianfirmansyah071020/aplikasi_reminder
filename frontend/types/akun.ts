import type { Role } from "@/services/access.service";

export type AkunForm = {
  id_petugas: number;
  instansi_id: number;
  username: string;
  password: string;
  role_ids?: number[];
};

export type Akun = {
  id: number;
  id_petugas: number;
  instansi_id: number;
  username: string;
  level?: string; // primary role turunan dari roles, bukan kolom tabel akun
  role_ids?: number[];
  roles?: Role[];
};

export type ApiResponse<T> = {
  data: T;
  message?: string;
  meta?: {
    page?: number;
    limit?: number;
    total?: number;
    total_page?: number;
  };
};

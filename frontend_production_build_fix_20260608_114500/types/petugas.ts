import { Instansi } from "@/types/instansi";

// ========================
// AKUN
// ========================
export type Akun = {
  id: number;
  username: string;
};

// ========================
// PETUGAS
// ========================
export type Petugas = {
  id: number;

  // relasi instansi
  instansi_id: number;
  instansi?: Instansi;
  nama_instansi?: string;

  // data petugas
  nama_petugas: string;
  nik_petugas: string;
  telepon_petugas: string;

  // status
  status_petugas: number;

  // akun
  is_have_account: boolean;
  akun?: Akun;

  // timestamp
  created_at?: string;
  updated_at?: string;
};

// ========================
// FORM
// ========================
export type PetugasForm = {
  // relasi instansi
  instansi_id?: number;

  // data petugas
  nama_petugas: string;
  nik_petugas: string;
  telepon_petugas: string;

  // status
  status_petugas: number;

  // akun optional
  akun?: {
    username: string;
    password: string;
  };
};

// ========================
// API RESPONSE
// ========================
export type ApiResponse<T> = {
  data: T;
  message?: string;

  meta?: {
    page?: number;
    limit?: number;
    total?: number;
    total_page?: number;
    pages?: number;
  };
};

export type JenisAplikasi = {
  id: number;
  nama_aplikasi: string;
  status: number;
  created_at?: string;
  updated_at?: string;
};

export type JenisAplikasiForm = {
  nama_aplikasi: string;
  status: number;
};

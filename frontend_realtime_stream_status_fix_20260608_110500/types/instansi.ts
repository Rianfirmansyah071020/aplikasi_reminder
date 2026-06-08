export interface Instansi {
  id: number;
  nama_instansi: string;
  token_instansi: string;
  token_telegram_bot?: string;
  alamat_instansi?: string;
  telepon_instansi?: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}
export interface InstansiForm {
  nama_instansi: string;
  token_instansi: string;
  token_telegram_bot: string;
  alamat_instansi: string;
  telepon_instansi: string;
  status: number;
}

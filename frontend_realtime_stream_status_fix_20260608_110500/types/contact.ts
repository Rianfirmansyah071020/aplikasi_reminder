export interface Contact {
  id: number;
  instansi_id?: number;
  nama_instansi?: string;
  instansi_label?: string;
  name: string;
  identifier: string;
  phone: string;
  chat_id: string;
  status: number;
  created_at?: string | null;
  updated_at?: string | null;
}

export interface ContactForm {
  instansi_id?: number | "";
  name: string;
  identifier: string;
  phone: string;
  chat_id: string;
  status: number;
}

export interface ContactTestResponse {
  channel: "telegram" | "whatsapp";
  target?: {
    contact_id: number;
    name: string;
    identifier: string;
    phone?: string;
    chat_id?: string;
    instansi_id: number;
  };
  response_code?: number;
  response_body?: string;
  duration_ms?: number;
}

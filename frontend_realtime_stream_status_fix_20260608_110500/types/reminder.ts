export type ReminderTargetMode = "one" | "many" | "all";

export interface Reminder {
  id_reminder: number;
  id_contact: number;
  instansi_id?: number;
  name?: string;
  phone?: string;
  chat_id?: string;
  token_instansi?: string;
  pesan_reminder: string;
  waktu_kirim_reminder: string;
  status_reminder: "pending" | "processing" | "send" | "partial" | "failed";
}

export interface ReminderForm {
  target_mode?: ReminderTargetMode;
  id_contact: number;
  id_contacts?: number[];
  pesan_reminder: string;
  tanggal_mulai: string;
  jumlah_pengulangan: number | string;
  interval_hari: number | string;
  status_reminder?: "pending" | "processing" | "send" | "partial" | "failed";
}

export type CountResponse = {
  data: {
    total: number;
  };
};

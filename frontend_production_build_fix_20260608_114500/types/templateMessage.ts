export type TemplateMessage = {
  id: number;
  id_jenis_template: number;
  nama_template: string;
  type: string;
  message: string;
  status: number;
  created_at: string;
  updated_at: string;
};

export type TemplateMessageForm = {
  id_jenis_template: number;
  message: string;
  status: number;
};

export type ApiResponse<T> = {
  code: number;
  message: string;
  data: T;
};

type TemplateMessageResponse = {
  message: string;
};

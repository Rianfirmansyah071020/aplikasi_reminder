export type JenisTemplate = {
  id: number;
  nama_template: string;
  status: number;
  created_at?: string;
  updated_at?: string;
};

export type JenisTemplateForm = {
  nama_template: string;
  status: number;
};

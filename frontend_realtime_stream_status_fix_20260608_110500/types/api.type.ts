export type ApiResponse<T> = {
  data: T;
  message?: string;
};

export type PaginationMeta = {
  page: number;
  limit: number;
  total: number;
  pages?: number;
  total_page?: number;
  has_next?: boolean;
  has_prev?: boolean;
  search?: string;
};

export type ListResponse<T> = {
  data: {
    data: T[];
    meta: PaginationMeta;
  };
  message?: string;
};

export type CountResponse = {
  data: {
    total: number;
  };
};

export type OptionItem = {
  value: string | number;
  label: string;
  description?: string;
  badge?: string;
  disabled?: boolean;
  meta?: Record<string, unknown>;
};

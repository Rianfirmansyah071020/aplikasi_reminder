"use client";

import { useEffect, useState } from "react";
import SearchableSelect, { type SearchableSelectOption, type SearchableSelectValue } from "./SearchableSelect";

type Props = {
  label?: string;
  value?: SearchableSelectValue | null;
  onChange: (value: SearchableSelectValue | "") => void;
  loadOptions: (search?: string) => Promise<SearchableSelectOption[]>;
  placeholder?: string;
  helperText?: string;
  error?: string;
  disabled?: boolean;
  allowClear?: boolean;
};

export default function AsyncSelect(props: Props) {
  const [options, setOptions] = useState<SearchableSelectOption[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    let mounted = true;
    setLoading(true);
    props.loadOptions()
      .then((items) => mounted && setOptions(items))
      .catch(() => mounted && setOptions([]))
      .finally(() => mounted && setLoading(false));
    return () => {
      mounted = false;
    };
  }, [props.loadOptions]);

  return (
    <SearchableSelect
      {...props}
      options={options}
      placeholder={loading ? "Memuat data..." : props.placeholder}
      disabled={props.disabled || loading}
    />
  );
}

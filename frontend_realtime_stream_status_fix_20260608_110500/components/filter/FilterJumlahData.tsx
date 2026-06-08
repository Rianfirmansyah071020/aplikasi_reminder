"use client";

import React from "react";

type Props = {
  value: number;
  onChange: (val: number) => void;
};

export default function FilterJumlahData({ value, onChange }: Props) {
  const options = [10, 15, 20, 25, 50, 100];

  return (
    <div className="flex items-center gap-2">
      <span className="text-sm text-gray-600">Tampilkan</span>

      <select
        value={value}
        onChange={(e) => onChange(Number(e.target.value))}
        className="px-3 py-2 rounded-lg border text-black text-sm bg-white focus:ring-2 focus:ring-blue-500 outline-none"
      >
        {options.map((opt) => (
          <option key={opt} value={opt}>
            {opt}
          </option>
        ))}
      </select>

      <span className="text-sm text-gray-600">data</span>
    </div>
  );
}

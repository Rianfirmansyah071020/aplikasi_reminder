"use client";

import { useEffect, useState } from "react";
import { PetugasService } from "@/services/petugas.service";
import { Petugas } from "@/types/petugas";

export function usePetugas() {
  const [data, setData] = useState<Petugas[]>([]);

  useEffect(() => {
    const load = async () => {
      const res = await PetugasService.getAll();

      setData(Array.isArray(res.data) ? res.data : []);
    };

    load();
  }, []);

  const fetchData = async () => {
    const res = await PetugasService.getAll();

    setData(Array.isArray(res.data) ? res.data : []);
  };

  return { data, fetchData };
}

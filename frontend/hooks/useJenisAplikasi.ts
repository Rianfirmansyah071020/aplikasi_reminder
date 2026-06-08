"use client";

import { useEffect, useState } from "react";
import { JenisAplikasi } from "@/types/jenisAplikasi";
import { JenisAplikasiService } from "@/services/jenisAplikasi.service";

export function useJenisAplikasi() {
  const [data, setData] = useState<JenisAplikasi[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchData = async () => {
    setLoading(true);
    try {
      const res = await JenisAplikasiService.getAll();

      setData(res.data || []);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, []);

  return { data, loading, fetchData };
}

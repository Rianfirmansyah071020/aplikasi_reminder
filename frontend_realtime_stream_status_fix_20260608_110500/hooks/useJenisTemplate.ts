import { useEffect, useState } from "react";
import { JenisTemplate } from "@/types/jenisTemplate";
import { JenisTemplateService } from "@/services/jenisTemplate.service";

export function useJenisTemplate() {
  const [data, setData] = useState<JenisTemplate[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchData = async () => {
    setLoading(true);
    try {
      const res = await JenisTemplateService.getAll();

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

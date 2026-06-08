import { useState, useEffect } from "react";
import { TemplateMessage } from "@/types/templateMessage";
import { TemplateMessageService } from "@/services/templateMessage.service";

export function useTemplateMessage() {
  const [data, setData] = useState<TemplateMessage[]>([]);

  const fetchData = async () => {
    const res = await TemplateMessageService.getAll();

    // ✅ ambil data hasil normalisasi
    setData(res.data);
  };

  useEffect(() => {
    fetchData();
  }, []);

  return { data, fetchData };
}

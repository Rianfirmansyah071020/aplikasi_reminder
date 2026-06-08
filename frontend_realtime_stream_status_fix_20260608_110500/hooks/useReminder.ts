"use client";

import { useEffect, useState } from "react";
import { Reminder } from "@/types/reminder";
import { ReminderService } from "@/services/reminder.service";

export function useReminder() {
  const [data, setData] = useState<Reminder[]>([]);
  const [total, setTotal] = useState(0);
  const [totalPage, setTotalPage] = useState(1);

  const [page, setPage] = useState(1);
  const [limit] = useState(25);

  const [search, setSearch] = useState("");
  const [debouncedSearch, setDebouncedSearch] = useState("");

  const [loading, setLoading] = useState(false);

  // debounce
  useEffect(() => {
    const handler = setTimeout(() => {
      setDebouncedSearch(search);
    }, 300);

    return () => clearTimeout(handler);
  }, [search]);

  useEffect(() => {
    setPage(1);
  }, [debouncedSearch]);

  const fetchData = async () => {
    try {
      setLoading(true);

      const res = await ReminderService.getAll({
        page,
        limit,
        search: debouncedSearch,
      });

      setData(res.data);
      setTotal(res.meta.total);
      setTotalPage(res.meta.pages);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, [page, debouncedSearch]);

  return {
    data,
    total,
    totalPage,
    page,
    setPage,
    search,
    setSearch,
    loading,
    fetchData,
  };
}

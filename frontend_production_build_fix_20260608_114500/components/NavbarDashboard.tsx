"use client";

import IconButton from "@/components/ui/IconButton";
import { getInstansi, getPetugas, getUser, loadSession } from "@/lib/auth";
import { useRealtime } from "@/hooks/useRealtime";
import { authService } from "@/services/auth.service";
import type { RealtimeMessage } from "@/types/delivery";
import { Bell, LogOut, Menu, Settings, User, Wifi } from "lucide-react";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

type NotificationItem = {
  id: string;
  title: string;
  description: string;
  createdAt: string;
  read: boolean;
};

function notificationFromEvent(message: RealtimeMessage): NotificationItem {
  const event = message.event || "realtime.updated";
  const [module = "Aplikasi", action = "updated"] = event.split(".");
  return {
    id: `${event}-${message.timestamp || message.sent_at}-${Math.random()}`,
    title: `${module.replace(/_/g, " ")} ${action}`,
    description: `Data ${module.replace(/_/g, " ")} diperbarui realtime.`,
    createdAt: message.timestamp || message.sent_at || new Date().toISOString(),
    read: false,
  };
}


function formatNavbarRealtimeStatus(value: string) {
  switch (value) {
    case "connected":
      return "Realtime";
    case "connecting":
      return "Menghubungkan";
    case "disabled":
      return "Nonaktif";
    case "error":
      return "Stream error";
    case "disconnected":
      return "Terputus";
    default:
      return value || "Realtime";
  }
}

export default function NavbarDashboard({ onToggleSidebar }: { onToggleSidebar: () => void }) {
  const [open, setOpen] = useState(false);
  const [notificationOpen, setNotificationOpen] = useState(false);
  const [notifications, setNotifications] = useState<NotificationItem[]>([]);
  const router = useRouter();
  const [petugas, setPetugas] = useState<any>(null);
  const [user, setUser] = useState<any>(null);
  const [instansi, setInstansi] = useState<any>(null);
  const realtime = useRealtime({
    onMessage: (message) => {
      setNotifications((items) => [notificationFromEvent(message), ...items].slice(0, 20));
    },
  });
  const unread = notifications.filter((item) => !item.read).length;

  useEffect(() => {
    const applySession = () => {
      setPetugas(getPetugas());
      setUser(getUser());
      setInstansi(getInstansi());
    };
    applySession();
    loadSession().then(applySession);
    window.addEventListener("auth:session", applySession);
    return () => window.removeEventListener("auth:session", applySession);
  }, []);

  const handleLogout = async () => {
    await authService.logout();
    router.push("/login");
  };

  const openNotifications = () => {
    setNotificationOpen((value) => !value);
    setNotifications((items) => items.map((item) => ({ ...item, read: true })));
  };

  return (
    <header className="sticky top-0 z-30 border-b border-slate-200/70 bg-white/82 px-4 py-3 shadow-sm backdrop-blur-2xl md:px-6">
      <div className="flex items-center justify-between gap-3">
        <div className="flex min-w-0 items-center gap-3">
          <IconButton label="Buka menu" icon={<Menu size={20} />} onClick={onToggleSidebar} variant="ghost" />
          <div className="hidden min-w-0 md:block">
            <p className="text-xs font-black uppercase tracking-[0.22em] text-slate-400">Workspace</p>
            <h2 className="truncate text-sm font-black text-slate-900">{instansi?.nama_instansi || "Reminder Management"}</h2>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <div className="hidden items-center gap-2 rounded-2xl border border-slate-200 bg-white/90 px-3 py-2 text-xs font-bold text-slate-600 shadow-sm md:flex">
            <Wifi size={15} className={realtime.status === "connected" ? "text-emerald-600" : "text-amber-500"} />
            {formatNavbarRealtimeStatus(realtime.status)}
          </div>
          <div className="relative">
            <IconButton label="Notifikasi" icon={<Bell size={18} />} onClick={openNotifications} variant="secondary" />
            {unread > 0 ? <span className="absolute -right-1 -top-1 rounded-full bg-rose-600 px-1.5 py-0.5 text-[0.62rem] font-black text-white">{unread}</span> : null}
            {notificationOpen && (
              <div className="absolute right-0 mt-3 w-80 overflow-hidden rounded-[1.25rem] border border-slate-200 bg-white shadow-2xl">
                <div className="border-b border-slate-100 px-4 py-3">
                  <p className="text-sm font-black text-slate-900">Realtime Update</p>
                  <p className="text-xs text-slate-500">Notifikasi perubahan data terbaru.</p>
                </div>
                <div className="max-h-80 overflow-y-auto">
                  {notifications.length === 0 ? (
                    <div className="p-4 text-sm text-slate-500">Belum ada notifikasi.</div>
                  ) : (
                    notifications.map((item) => (
                      <div key={item.id} className="border-b border-slate-100 p-4 last:border-0">
                        <p className="text-sm font-bold capitalize text-slate-900">{item.title}</p>
                        <p className="mt-1 text-xs text-slate-500">{item.description}</p>
                      </div>
                    ))
                  )}
                </div>
              </div>
            )}
          </div>

          <div className="relative">
            <button
              onClick={() => setOpen((value) => !value)}
              className="flex items-center gap-3 rounded-2xl border border-slate-200 bg-white/92 px-3 py-2 text-left shadow-sm transition hover:border-blue-300"
              title="Menu akun"
            >
              <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-gradient-to-br from-blue-600 to-violet-600 text-white">
                <User size={17} />
              </span>
              <span className="hidden min-w-0 md:block">
                <b className="block truncate text-sm text-slate-900">{petugas?.nama_petugas || user?.username || "User"}</b>
                <span className="text-xs text-slate-500">{user?.level || "akun"}</span>
              </span>
            </button>

            {open && (
              <div className="absolute right-0 mt-3 w-56 overflow-hidden rounded-[1.25rem] border border-slate-200 bg-white shadow-2xl">
                <button className="flex w-full items-center gap-3 px-4 py-3 text-sm font-medium text-slate-700 transition hover:bg-slate-50" onClick={() => router.push("/dashboard/profile")}>
                  <User size={18} className="text-blue-600" /> Profile
                </button>
                <button className="flex w-full items-center gap-3 px-4 py-3 text-sm font-medium text-slate-700 transition hover:bg-slate-50" onClick={() => router.push("/dashboard/settings")}>
                  <Settings size={18} className="text-violet-600" /> Settings
                </button>
                <div className="h-px bg-slate-100" />
                <button onClick={handleLogout} className="flex w-full items-center gap-3 px-4 py-3 text-sm font-bold text-rose-600 transition hover:bg-rose-50">
                  <LogOut size={18} /> Logout
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
    </header>
  );
}

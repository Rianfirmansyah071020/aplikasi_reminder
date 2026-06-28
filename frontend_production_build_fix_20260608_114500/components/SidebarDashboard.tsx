"use client";

import {
  Activity,
  BookOpen,
  Building2,
  ContactRound,
  Database,
  FileText,
  Gauge,
  KeyRound,
  Layers,
  MessageSquare,
  RadioTower,
  Settings,
  ShieldCheck,
  UserRound,
  Users,
  X,
} from "lucide-react";

import { usePathname, useRouter } from "next/navigation";
import clsx from "clsx";
import { ReactNode, useEffect, useMemo, useState } from "react";

import { getInstansi, getRole, loadSession } from "@/lib/auth";
import { AccessService } from "@/services/access.service";

type Props = {
  open: boolean;
  collapsed: boolean;
  onClose: () => void;
};

type MenuItem = {
  label: string;
  icon: ReactNode;
  path: string;
  roles: string[];
  permission: string;
  group: string;
};

const menu: MenuItem[] = [
  { label: "Dashboard", icon: <Gauge size={20} />, path: "/dashboard", roles: ["super_admin", "admin", "petugas"], permission: "dashboard.view", group: "Utama" },
  { label: "Instansi", icon: <Building2 size={20} />, path: "/dashboard/instansi", roles: ["super_admin"], permission: "instansi.list", group: "Master" },
  { label: "Petugas", icon: <UserRound size={20} />, path: "/dashboard/petugas", roles: ["super_admin", "admin"], permission: "petugas.list", group: "Master" },
  { label: "Contact", icon: <ContactRound size={20} />, path: "/dashboard/contacts", roles: ["super_admin", "admin", "petugas"], permission: "contacts.view", group: "Operasional" },
  { label: "Reminder", icon: <Database size={20} />, path: "/dashboard/reminders", roles: ["super_admin", "admin", "petugas"], permission: "reminder.list", group: "Operasional" },
  { label: "Jenis Template", icon: <Layers size={20} />, path: "/dashboard/jenis-template", roles: ["super_admin", "admin", "petugas"], permission: "jenis_template.list", group: "Template" },
  { label: "Template Message", icon: <MessageSquare size={20} />, path: "/dashboard/template-messages", roles: ["super_admin", "admin", "petugas"], permission: "template_messages.view", group: "Template" },
  { label: "Jenis Aplikasi", icon: <Layers size={20} />, path: "/dashboard/jenis-aplikasi", roles: ["super_admin", "admin"], permission: "jenis_aplikasi.list", group: "Konfigurasi" },
  { label: "Langganan", icon: <ShieldCheck size={20} />, path: "/dashboard/subscription", roles: ["super_admin", "admin"], permission: "subscription.detail", group: "Kontrol" },
  { label: "Akses", icon: <KeyRound size={20} />, path: "/dashboard/access", roles: ["super_admin", "admin"], permission: "role.list", group: "Kontrol" },
  { label: "Audit Logs", icon: <FileText size={20} />, path: "/dashboard/audit-logs", roles: ["super_admin", "admin"], permission: "audit_logs.view", group: "Monitoring" },
  { label: "Delivery Logs", icon: <Activity size={20} />, path: "/dashboard/delivery-logs", roles: ["super_admin", "admin", "petugas"], permission: "delivery_logs.view", group: "Monitoring" },
  { label: "System Status", icon: <RadioTower size={20} />, path: "/dashboard/system-status", roles: ["super_admin", "admin"], permission: "system_status.view", group: "System" },
  { label: "Dokumentasi", icon: <BookOpen size={20} />, path: "/dashboard/documentation", roles: ["super_admin", "admin", "petugas"], permission: "dashboard.view", group: "System" },
  { label: "Profil Saya", icon: <UserRound size={20} />, path: "/dashboard/profile", roles: ["super_admin", "admin", "petugas"], permission: "dashboard.view", group: "Akun" },
  { label: "Konfigurasi", icon: <Settings size={20} />, path: "/dashboard/settings", roles: ["super_admin", "admin"], permission: "settings.list", group: "System" },
];

export default function SidebarDashboard({ open, collapsed, onClose }: Props) {
  const router = useRouter();
  const pathname = usePathname();
  const [mounted, setMounted] = useState(false);
  const [role, setRole] = useState<string | null>(null);
  const [permissions, setPermissions] = useState<string[]>([]);
  const [namaInstansi, setNamaInstansi] = useState("Reminder Pro");

  useEffect(() => {
    setMounted(true);
    const applySession = () => {
      setRole(getRole());
      const instansi = getInstansi();
      if (instansi?.nama_instansi) setNamaInstansi(instansi.nama_instansi);
    };
    applySession();
    loadSession().then(applySession);

    AccessService.me()
      .then((res) => {
        setPermissions(res.permissions ?? []);
        if (res.level) setRole(res.level);
      })
      .catch(() => setPermissions([]));
  }, []);

  const groupedMenu = useMemo(() => {
    const hasPermission = (permission: string) => {
      if (role === "super_admin" || permissions.includes("*")) return true;
      return permissions.includes(permission) || permissions.includes(permission.replace(/\.[^.]+$/, ".manage"));
    };

    const filtered = menu.filter((item) => {
      const roleFallback = permissions.length === 0 && item.roles.includes(role || "");
      return hasPermission(item.permission) || roleFallback;
    });

    return filtered.reduce<Record<string, MenuItem[]>>((acc, item) => {
      acc[item.group] = acc[item.group] || [];
      acc[item.group].push(item);
      return acc;
    }, {});
  }, [permissions, role]);

  if (!mounted) return null;

  return (
    <>
      {open && <div className="fixed inset-0 z-40 bg-slate-950/50 backdrop-blur-sm md:hidden" onClick={onClose} />}

      <aside
        className={clsx(
          "fixed left-0 top-0 z-50 flex h-dvh flex-col md:static md:h-screen",
          "border-r border-slate-200/70 bg-white/88 text-slate-900 shadow-2xl backdrop-blur-2xl",
          "transition-all duration-300 ease-in-out",
          open ? "translate-x-0" : "-translate-x-full md:translate-x-0",
          collapsed ? "md:w-24" : "md:w-72",
          "w-72 md:w-auto",
        )}
      >
        <div className="relative overflow-hidden border-b border-slate-200/70 p-4">
          <div className="absolute inset-0 bg-gradient-to-br from-blue-100/85 via-violet-50 to-transparent" />
          <div className="relative flex items-center justify-between gap-3">
            <div className={clsx("min-w-0", collapsed ? "md:hidden" : "block")}>
              <div className="flex items-center gap-2">
                <div className="flex h-10 w-10 items-center justify-center rounded-2xl bg-gradient-to-br from-blue-600 to-violet-600 text-white shadow-lg">
                  <Users size={18} />
                </div>
                <div className="min-w-0">
                  <p className="truncate text-sm font-black">{namaInstansi}</p>
                  <p className="text-xs capitalize text-slate-500">{role || "user"}</p>
                </div>
              </div>
            </div>
            <button className="rounded-xl p-2 text-slate-500 hover:bg-slate-100 md:hidden" onClick={onClose}>
              <X size={18} />
            </button>
          </div>
        </div>

        <nav className="flex-1 overflow-y-auto px-3 py-4">
          {Object.keys(groupedMenu).length === 0 ? (
            <div className="rounded-2xl border border-slate-200 bg-slate-50 p-4 text-sm text-slate-500">Tidak ada menu</div>
          ) : (
            (Object.entries(groupedMenu) as [string, MenuItem[]][]).map(([group, items]) => (
              <div key={group} className="mb-5">
                <p className={clsx("mb-2 px-3 text-[0.65rem] font-black uppercase tracking-[0.22em] text-slate-400", collapsed ? "md:hidden" : "block")}>
                  {group}
                </p>
                <div className="space-y-1">
                  {items.map((item) => {
                    const isActive = pathname === item.path || pathname.startsWith(item.path + "/");
                    return (
                      <SidebarItem
                        key={item.path}
                        icon={item.icon}
                        label={item.label}
                        collapsed={collapsed}
                        active={isActive}
                        onClick={() => {
                          router.push(item.path);
                          onClose();
                        }}
                      />
                    );
                  })}
                </div>
              </div>
            ))
          )}
        </nav>
      </aside>
    </>
  );
}

function SidebarItem({ icon, label, collapsed, active, onClick }: { icon: ReactNode; label: string; collapsed: boolean; active?: boolean; onClick?: () => void }) {
  return (
    <button
      onClick={onClick}
      className={clsx(
        "group flex w-full items-center gap-3 rounded-2xl px-3 py-2.5 text-left text-sm font-semibold transition-all",
        active ? "bg-slate-950 text-white shadow-lg" : "text-slate-600 hover:bg-slate-100 hover:text-slate-950",
        collapsed ? "md:justify-center" : "justify-start",
      )}
      title={label}
    >
      <span className={clsx("flex h-9 w-9 items-center justify-center rounded-xl transition", active ? "bg-white/15 text-white" : "bg-blue-50 text-blue-600 group-hover:bg-white")}>{icon}</span>
      <span className={clsx("truncate", collapsed ? "md:hidden" : "block")}>{label}</span>
    </button>
  );
}

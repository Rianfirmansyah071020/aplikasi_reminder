"use client";

import PageHeader from "@/components/ui/PageHeader";
import { SystemService, type SystemStatus } from "@/services/system.service";
import { Activity, DatabaseZap, RefreshCcw, RadioTower, ServerCog } from "lucide-react";
import { useCallback, useEffect, useState, type ReactNode } from "react";

export default function SystemStatusPage() {
  const [status, setStatus] = useState<SystemStatus | null>(null);
  const [loading, setLoading] = useState(false);

  const fetchStatus = useCallback(async () => {
    setLoading(true);
    try {
      setStatus(await SystemService.status());
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => { fetchStatus(); }, [fetchStatus]);

  return (
    <div className="premium-page space-y-6">
      <PageHeader title="System Status" subtitle="Health check aplikasi, database, worker, realtime, versi, dan uptime." actions={<button className="premium-button-secondary" onClick={fetchStatus}><RefreshCcw size={16} className={loading ? "animate-spin" : ""} /> Refresh</button>} />
      <section className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
        <StatusCard icon={<ServerCog />} label="App" value={status?.app_status || "-"} />
        <StatusCard icon={<DatabaseZap />} label="Database" value={status?.database_status || "-"} />
        <StatusCard icon={<Activity />} label="Worker" value={status?.worker_status || "-"} />
        <StatusCard icon={<RadioTower />} label="Realtime" value={status?.realtime_status || "-"} />
      </section>
      <div className="premium-card rounded-[1.6rem] p-6">
        <h2 className="text-lg font-black text-slate-950">Detail Runtime</h2>
        <div className="mt-4 grid grid-cols-1 gap-3 md:grid-cols-2">
          <Info label="Version" value={status?.version} />
          <Info label="Environment" value={status?.environment} />
          <Info label="Uptime" value={status ? `${status.uptime_seconds}s` : "-"} />
          <Info label="Go Version" value={status?.go_version} />
        </div>
      </div>
    </div>
  );
}

function StatusCard({ icon, label, value }: { icon: ReactNode; label: string; value: string }) {
  return <div className="premium-card rounded-[1.4rem] p-5"><div className="flex items-center justify-between"><div><p className="text-sm font-bold text-slate-500">{label}</p><p className="mt-2 text-2xl font-black text-slate-950">{value}</p></div><div className="rounded-2xl bg-blue-600 p-3 text-white">{icon}</div></div></div>;
}
function Info({ label, value }: { label: string; value?: string }) {
  return <div className="rounded-2xl border border-slate-200 bg-white/80 p-4"><p className="text-xs font-black uppercase tracking-widest text-slate-400">{label}</p><p className="mt-1 font-bold text-slate-800">{value || "-"}</p></div>;
}

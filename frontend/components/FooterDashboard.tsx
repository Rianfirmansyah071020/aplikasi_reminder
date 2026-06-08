"use client";

export default function FooterDashboard() {
  return (
    <footer className="border-t border-slate-200/70 bg-white/60 backdrop-blur-xl">
      <div className="flex flex-col gap-1 px-6 py-3 text-xs text-slate-500 md:flex-row md:items-center md:justify-between">
        <span>© {new Date().getFullYear()} Reminder Management</span>
        <span className="font-semibold text-emerald-600">System Online</span>
      </div>
    </footer>
  );
}

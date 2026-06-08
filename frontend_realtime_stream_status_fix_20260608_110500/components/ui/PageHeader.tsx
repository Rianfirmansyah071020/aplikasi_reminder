import { ReactNode } from "react";

export default function PageHeader({
  title,
  subtitle,
  actions,
  eyebrow = "Control Center",
  icon,
}: {
  title: string;
  subtitle?: string;
  actions?: ReactNode;
  eyebrow?: string;
  icon?: ReactNode;
}) {
  return (
    <section className="macbook-card overflow-hidden rounded-[2rem] p-5 md:p-7">
      <div className="mb-5 flex items-center gap-2" aria-hidden="true">
        <span className="h-3 w-3 rounded-full bg-rose-300 shadow-sm" />
        <span className="h-3 w-3 rounded-full bg-amber-300 shadow-sm" />
        <span className="h-3 w-3 rounded-full bg-emerald-300 shadow-sm" />
      </div>
      <div className="flex flex-col gap-5 lg:flex-row lg:items-center lg:justify-between">
        <div className="min-w-0">
          <div className="inline-flex items-center gap-2 rounded-full border border-blue-100 bg-blue-50 px-3 py-1 text-xs font-black uppercase tracking-[0.22em] text-blue-700 shadow-sm">
            {icon ? <span className="text-blue-600">{icon}</span> : null}
            {eyebrow}
          </div>
          <h1 className="mt-4 text-2xl font-black tracking-tight text-slate-950 md:text-3xl">
            {title}
          </h1>
          {subtitle ? <p className="mt-2 max-w-3xl text-sm leading-6 text-slate-500">{subtitle}</p> : null}
        </div>
        {actions ? <div className="flex flex-wrap items-center gap-2">{actions}</div> : null}
      </div>
    </section>
  );
}

import PageHeader from "@/components/ui/PageHeader";
import { BookOpenCheck, CheckCircle2, FileText, Layers3, MessageSquareText, Send, ShieldCheck } from "lucide-react";

const steps = [
  { title: "Mulai", body: "Pastikan instansi, petugas, akun, dan role permission sudah dibuat sebelum data operasional dipakai.", icon: ShieldCheck },
  { title: "Kontak", body: "Input kontak manual atau import. Pastikan nomor WhatsApp/Telegram valid dan tidak duplikat.", icon: MessageSquareText },
  { title: "Template", body: "Buat template pesan dengan variable seperti {nama}, {tanggal}, {jam}, {instansi}, dan {pesan}.", icon: Layers3 },
  { title: "Reminder", body: "Pilih kontak, channel, template/pesan, jadwal kirim, lalu pantau status pada Delivery Logs.", icon: Send },
  { title: "Subscription", body: "Admin memantau plan, quota, upload pembayaran, serta verifikasi pembayaran.", icon: FileText },
];

export default function DocumentationPage() {
  return (
    <main className="premium-page dashboard-macbook-page space-y-6">
      <PageHeader
        title="Panduan Penggunaan Manajemen Message"
        subtitle="Dokumentasi ringkas untuk admin instansi dan petugas non-teknis agar bisa mengoperasikan aplikasi reminder secara aman."
        eyebrow="User Documentation"
        icon={<BookOpenCheck size={14} />}
      />

      <section className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
        {steps.map(({ title, body, icon: Icon }, index) => (
          <article key={title} className="macbook-card group rounded-[1.6rem] p-5 transition hover:-translate-y-0.5 md:p-6">
            <div className="mb-5 macbook-window-dots" aria-hidden="true"><span /><span /><span /></div>
            <div className="flex items-start gap-4">
              <span className="macbook-icon-token shrink-0"><Icon size={20} /></span>
              <div className="min-w-0">
                <p className="text-xs font-black uppercase tracking-[0.22em] text-blue-600">Step {index + 1}</p>
                <h2 className="mt-2 text-lg font-black text-slate-950">{title}</h2>
                <p className="mt-2 text-sm leading-6 text-slate-600">{body}</p>
              </div>
            </div>
          </article>
        ))}
      </section>

      <section className="macbook-card rounded-[1.6rem] p-5 md:p-6">
        <div className="mb-4 macbook-window-dots" aria-hidden="true"><span /><span /><span /></div>
        <div className="grid gap-4 md:grid-cols-[auto_1fr] md:items-start">
          <span className="macbook-icon-token"><CheckCircle2 size={22} /></span>
          <div>
            <h2 className="text-xl font-black text-slate-950">Patokan Operasional</h2>
            <p className="mt-2 max-w-4xl text-sm leading-6 text-slate-600">
              Gunakan alur kiri ke kanan: siapkan master data, buat template pesan, jadwalkan reminder, lalu validasi hasil pengiriman dari delivery logs. Semua halaman dashboard menggunakan light-only MacBook style agar konsisten dan mudah dibaca.
            </p>
          </div>
        </div>
      </section>
    </main>
  );
}

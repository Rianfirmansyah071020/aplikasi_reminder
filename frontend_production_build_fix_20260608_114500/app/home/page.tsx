"use client";

import Image from "next/image";
import { motion } from "framer-motion";

import {
  ArrowRight,
  BadgeCheck,
  BarChart3,
  BellRing,
  CalendarClock,
  CheckCircle2,
  Clock3,
  Database,
  Headphones,
  LayoutDashboard,
  Mail,
  Menu,
  MessageCircle,
  MessageCircleMore,
  PhoneCall,
  Send,
  ShieldCheck,
  Smartphone,
  Sparkles,
  TimerReset,
  UsersRound,
  X,
  Zap,
} from "lucide-react";

import { useRouter } from "next/navigation";
import { useState } from "react";

const whatsappNumber = "62853321121212";
const whatsappMessage =
  "Halo, saya tertarik dengan aplikasi ReminderPro. Saya ingin konsultasi lebih lanjut.";
const whatsappUrl = `https://wa.me/${whatsappNumber}?text=${encodeURIComponent(
  whatsappMessage,
)}`;

const features = [
  {
    title: "Automated Reminder",
    description:
      "Kirim pengingat otomatis berdasarkan jadwal, interval, status, dan kebutuhan operasional tanpa proses manual berulang.",
    icon: BellRing,
    color: "text-blue-500",
  },
  {
    title: "Multi Channel Notification",
    description:
      "Dukung pengiriman notifikasi melalui WhatsApp, Telegram, Email, dan channel komunikasi digital lainnya.",
    icon: MessageCircleMore,
    color: "text-purple-500",
  },
  {
    title: "Flexible Scheduling",
    description:
      "Atur reminder harian, mingguan, bulanan, custom interval, pre-reminder, dan pengulangan otomatis.",
    icon: Clock3,
    color: "text-emerald-500",
  },
  {
    title: "Realtime Monitoring",
    description:
      "Pantau status pengiriman, progres reminder, aktivitas pengguna, dan performa sistem secara realtime.",
    icon: BarChart3,
    color: "text-orange-500",
  },
];

const services = [
  {
    title: "Reminder Management",
    description:
      "Kelola data reminder, penerima pesan, jadwal pengiriman, template, dan status pengiriman dalam satu dashboard.",
    icon: CalendarClock,
  },
  {
    title: "Template Message",
    description:
      "Buat template pesan profesional untuk kebutuhan informasi, pengingat, konfirmasi, maupun follow-up otomatis.",
    icon: Mail,
  },
  {
    title: "User & Role Access",
    description:
      "Atur akses pengguna berdasarkan role agar sistem lebih aman, tertata, dan sesuai tanggung jawab kerja.",
    icon: UsersRound,
  },
  {
    title: "Report & Analytics",
    description:
      "Lihat laporan performa reminder, pesan terkirim, pesan gagal, aktivitas sistem, dan data evaluasi layanan.",
    icon: LayoutDashboard,
  },
];

const workflows = [
  {
    title: "Buat Template",
    description: "Susun format pesan reminder sesuai kebutuhan layanan.",
  },
  {
    title: "Atur Penerima",
    description: "Pilih penerima pesan berdasarkan data pengguna atau kontak.",
  },
  {
    title: "Jadwalkan Reminder",
    description: "Tentukan tanggal, waktu, interval, dan jumlah pengulangan.",
  },
  {
    title: "Kirim Otomatis",
    description: "Sistem mengirim pesan sesuai jadwal secara otomatis.",
  },
];

const channels = [
  {
    title: "WhatsApp",
    description: "Cocok untuk reminder cepat dan langsung dibaca pengguna.",
    icon: MessageCircle,
  },
  {
    title: "Email",
    description: "Ideal untuk pesan formal, laporan, dan dokumentasi.",
    icon: Mail,
  },
  {
    title: "Mobile Notification",
    description: "Dapat dikembangkan untuk push notification aplikasi mobile.",
    icon: Smartphone,
  },
];

const stats = [
  {
    value: "99.9%",
    label: "System Availability",
  },
  {
    value: "24/7",
    label: "Automation Engine",
  },
  {
    value: "Realtime",
    label: "Delivery Monitoring",
  },
];

export default function HomePage() {
  const router = useRouter();
  const [openMenu, setOpenMenu] = useState(false);

  const handleLogin = () => {
    router.push("/login");
  };

  return (
    <main className="relative overflow-hidden bg-white text-slate-950 transition-colors duration-300 dark:bg-[#020617] dark:text-white">
      {/* ================= BACKGROUND ================= */}
      <div className="absolute inset-0 -z-10 overflow-hidden">
        <div className="absolute inset-0 bg-[radial-gradient(circle_at_center,_rgba(148,163,184,0.18)_1px,_transparent_1px)] bg-[size:24px_24px] dark:bg-[radial-gradient(circle_at_center,_rgba(148,163,184,0.12)_1px,_transparent_1px)]" />
        <div className="absolute left-[-140px] top-[-120px] h-[520px] w-[520px] rounded-full bg-blue-500/20 blur-3xl" />
        <div className="absolute right-[-160px] top-[280px] h-[520px] w-[520px] rounded-full bg-purple-500/20 blur-3xl" />
        <div className="absolute bottom-[20%] left-1/2 h-[420px] w-[420px] -translate-x-1/2 rounded-full bg-cyan-500/10 blur-3xl" />
      </div>

      {/* ================= NAVBAR ================= */}
      <header className="fixed left-0 top-0 z-50 w-full border-b border-slate-200/70 bg-white/80 backdrop-blur-2xl dark:border-white/10 dark:bg-[#020617]/75">
        <div className="mx-auto flex max-w-7xl items-center justify-between px-6 py-4">
          {/* LOGO */}
          <button
            onClick={() => window.scrollTo({ top: 0, behavior: "smooth" })}
            className="flex items-center gap-3"
          >
            <div className="flex h-12 w-12 items-center justify-center rounded-2xl bg-gradient-to-br from-blue-600 to-purple-600 text-white shadow-lg shadow-blue-500/25">
              <BellRing className="h-6 w-6" />
            </div>

            <div className="text-left">
              <h1 className="text-lg font-black tracking-tight">ReminderPro</h1>
              <p className="text-xs font-medium text-slate-500 dark:text-slate-400">
                Smart Reminder Automation
              </p>
            </div>
          </button>

          {/* DESKTOP MENU */}
          <nav className="hidden items-center gap-8 text-sm font-semibold text-slate-600 dark:text-slate-300 lg:flex">
            <a href="#features" className="transition hover:text-blue-600">
              Fitur
            </a>
            <a href="#workflow" className="transition hover:text-blue-600">
              Cara Kerja
            </a>
            <a href="#services" className="transition hover:text-blue-600">
              Layanan
            </a>
            <a href="#about" className="transition hover:text-blue-600">
              Tentang
            </a>
            <a href="#contact" className="transition hover:text-blue-600">
              Kontak
            </a>
          </nav>

          {/* ACTION */}
          <div className="hidden items-center gap-3 lg:flex">
            <a
              href={whatsappUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="inline-flex items-center gap-2 rounded-2xl border border-emerald-500/20 bg-emerald-500/10 px-5 py-3 font-bold text-emerald-600 transition hover:-translate-y-0.5 hover:bg-emerald-500 hover:text-white dark:text-emerald-400"
            >
              <MessageCircle className="h-5 w-5" />
              WhatsApp
            </a>

            <button
              onClick={handleLogin}
              className="rounded-2xl bg-gradient-to-r from-blue-600 to-purple-600 px-5 py-3 font-bold text-white shadow-lg shadow-blue-500/20 transition hover:-translate-y-0.5 hover:shadow-xl"
            >
              Login
            </button>
          </div>

          {/* MOBILE MENU BUTTON */}
          <button
            onClick={() => setOpenMenu(!openMenu)}
            className="rounded-2xl border border-slate-200 bg-white/70 p-3 shadow-sm dark:border-white/10 dark:bg-white/10 lg:hidden"
            aria-label="Toggle menu"
          >
            {openMenu ? (
              <X className="h-5 w-5" />
            ) : (
              <Menu className="h-5 w-5" />
            )}
          </button>
        </div>

        {/* MOBILE MENU */}
        {openMenu && (
          <div className="border-t border-slate-200 bg-white/95 px-6 py-5 backdrop-blur-xl dark:border-white/10 dark:bg-[#020617]/95 lg:hidden">
            <div className="flex flex-col gap-4 text-sm font-semibold text-slate-700 dark:text-slate-300">
              <a href="#features" onClick={() => setOpenMenu(false)}>
                Fitur
              </a>
              <a href="#workflow" onClick={() => setOpenMenu(false)}>
                Cara Kerja
              </a>
              <a href="#services" onClick={() => setOpenMenu(false)}>
                Layanan
              </a>
              <a href="#about" onClick={() => setOpenMenu(false)}>
                Tentang
              </a>
              <a href="#contact" onClick={() => setOpenMenu(false)}>
                Kontak
              </a>

              <div className="mt-3 grid gap-3">
                <a
                  href={whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center justify-center gap-2 rounded-2xl bg-emerald-500 px-5 py-3 font-bold text-white"
                >
                  <MessageCircle className="h-5 w-5" />
                  Hubungi via WhatsApp
                </a>

                <button
                  onClick={handleLogin}
                  className="rounded-2xl bg-gradient-to-r from-blue-600 to-purple-600 px-5 py-3 font-bold text-white"
                >
                  Login
                </button>
              </div>
            </div>
          </div>
        )}
      </header>

      {/* ================= HERO ================= */}
      <section className="relative">
        <div className="mx-auto flex min-h-screen max-w-7xl items-center px-6 pb-24 pt-36">
          <div className="grid items-center gap-20 lg:grid-cols-2">
            {/* LEFT */}
            <motion.div
              initial={{ opacity: 0, y: 45 }}
              animate={{ opacity: 1, y: 0 }}
              transition={{ duration: 0.75 }}
              className="space-y-8"
            >
              <div className="inline-flex items-center gap-2 rounded-full border border-blue-500/20 bg-blue-500/10 px-4 py-2 backdrop-blur-xl">
                <CheckCircle2 className="h-4 w-4 text-blue-600 dark:text-blue-400" />
                <span className="text-sm font-bold text-blue-700 dark:text-blue-300">
                  Enterprise Reminder & Notification Platform
                </span>
              </div>

              <div className="space-y-6">
                <h1 className="max-w-4xl text-4xl font-black leading-tight tracking-tight md:text-7xl">
                  Otomatisasi Reminder yang{" "}
                  <span className="bg-gradient-to-r from-blue-600 via-cyan-500 to-purple-600 bg-clip-text text-transparent">
                    lebih cepat, rapi, dan terukur
                  </span>
                </h1>

                <p className="max-w-2xl text-lg leading-relaxed text-slate-600 dark:text-slate-300">
                  ReminderPro membantu organisasi mengelola pengingat,
                  notifikasi, dan komunikasi terjadwal secara otomatis melalui
                  sistem yang realtime, fleksibel, aman, dan siap digunakan
                  untuk kebutuhan operasional modern.
                </p>
              </div>

              <div className="flex flex-col gap-4 sm:flex-row">
                <button
                  onClick={handleLogin}
                  className="group inline-flex items-center justify-center gap-2 rounded-2xl bg-gradient-to-r from-blue-600 to-purple-600 px-7 py-4 font-bold text-white shadow-2xl shadow-blue-500/25 transition hover:-translate-y-1"
                >
                  Mulai Gunakan ReminderPro
                  <ArrowRight className="h-5 w-5 transition-transform group-hover:translate-x-1" />
                </button>

                <a
                  href={whatsappUrl}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="inline-flex items-center justify-center gap-2 rounded-2xl bg-emerald-500 px-7 py-4 font-bold text-white shadow-2xl shadow-emerald-500/20 transition hover:-translate-y-1 hover:bg-emerald-600"
                >
                  <MessageCircle className="h-5 w-5" />
                  Konsultasi via WhatsApp
                </a>
              </div>

              <div className="grid max-w-2xl gap-4 pt-4 sm:grid-cols-3">
                {stats.map((item) => (
                  <div
                    key={item.label}
                    className="rounded-3xl border border-slate-200 bg-white/70 p-5 shadow-sm backdrop-blur-xl dark:border-white/10 dark:bg-white/10"
                  >
                    <h3 className="text-3xl font-black">{item.value}</h3>
                    <p className="mt-1 text-sm text-slate-500 dark:text-slate-400">
                      {item.label}
                    </p>
                  </div>
                ))}
              </div>
            </motion.div>

            {/* RIGHT */}
            <motion.div
              initial={{ opacity: 0, scale: 0.92, rotateX: 10 }}
              animate={{ opacity: 1, scale: 1, rotateX: 0 }}
              transition={{ duration: 0.85, delay: 0.15 }}
              className="relative flex justify-center [perspective:1000px]"
            >
              <div className="absolute h-[480px] w-[480px] rounded-full bg-gradient-to-r from-blue-500/20 to-purple-500/20 blur-3xl" />

              <motion.div
                animate={{ y: [0, -14, 0] }}
                transition={{
                  duration: 5,
                  repeat: Infinity,
                  ease: "easeInOut",
                }}
                className="absolute -left-4 top-12 z-20 hidden rounded-3xl border border-slate-200 bg-white/80 p-4 shadow-xl backdrop-blur-xl dark:border-white/10 dark:bg-slate-900/80 sm:block"
              >
                <div className="flex items-center gap-3">
                  <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-emerald-500/10">
                    <Send className="h-6 w-6 text-emerald-500" />
                  </div>
                  <div>
                    <p className="text-sm font-black">Pesan Terkirim</p>
                    <p className="text-xs text-slate-500 dark:text-slate-400">
                      Monitoring realtime
                    </p>
                  </div>
                </div>
              </motion.div>

              <motion.div
                animate={{ y: [0, 14, 0] }}
                transition={{
                  duration: 6,
                  repeat: Infinity,
                  ease: "easeInOut",
                }}
                className="absolute -right-4 bottom-12 z-20 hidden rounded-3xl border border-slate-200 bg-white/80 p-4 shadow-xl backdrop-blur-xl dark:border-white/10 dark:bg-slate-900/80 sm:block"
              >
                <div className="flex items-center gap-3">
                  <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-blue-500/10">
                    <TimerReset className="h-6 w-6 text-blue-500" />
                  </div>
                  <div>
                    <p className="text-sm font-black">Auto Schedule</p>
                    <p className="text-xs text-slate-500 dark:text-slate-400">
                      Jadwal fleksibel
                    </p>
                  </div>
                </div>
              </motion.div>

              <div className="relative overflow-hidden rounded-[36px] border border-slate-200 bg-white/70 p-4 shadow-2xl shadow-blue-500/10 backdrop-blur-2xl dark:border-white/10 dark:bg-white/10">
                <Image
                  src="/images/banner3.png"
                  alt="ReminderPro Dashboard"
                  width={720}
                  height={520}
                  priority
                  className="rounded-[28px] object-cover"
                />
              </div>
            </motion.div>
          </div>
        </div>
      </section>

      {/* ================= FEATURES ================= */}
      <section id="features" className="px-6 py-28">
        <div className="mx-auto max-w-7xl">
          <SectionHeader
            badge="Fitur Utama"
            title="Semua kebutuhan reminder dalam satu platform"
            description="ReminderPro dirancang untuk membantu tim bekerja lebih efisien melalui pengiriman pesan otomatis, monitoring realtime, dan pengelolaan jadwal yang fleksibel."
          />

          <div className="mt-16 grid gap-8 md:grid-cols-2 xl:grid-cols-4">
            {features.map((feature, index) => {
              const Icon = feature.icon;

              return (
                <motion.div
                  key={feature.title}
                  initial={{ opacity: 0, y: 40 }}
                  whileInView={{ opacity: 1, y: 0 }}
                  viewport={{ once: true, margin: "-100px" }}
                  transition={{ duration: 0.55, delay: index * 0.1 }}
                  whileHover={{ y: -10 }}
                  className="group relative overflow-hidden rounded-[32px] border border-slate-200 bg-white/75 p-8 shadow-xl shadow-slate-200/40 backdrop-blur-xl transition dark:border-white/10 dark:bg-slate-900/60 dark:shadow-black/20"
                >
                  <div className="absolute inset-0 bg-gradient-to-br from-blue-500/5 to-purple-500/10 opacity-0 transition duration-500 group-hover:opacity-100" />

                  <div className="relative z-10">
                    <div className="mb-6 inline-flex rounded-2xl bg-slate-100 p-4 dark:bg-white/10">
                      <Icon className={`h-8 w-8 ${feature.color}`} />
                    </div>

                    <h3 className="text-2xl font-black">{feature.title}</h3>

                    <p className="mt-4 leading-relaxed text-slate-600 dark:text-slate-300">
                      {feature.description}
                    </p>
                  </div>
                </motion.div>
              );
            })}
          </div>
        </div>
      </section>

      {/* ================= WORKFLOW ================= */}
      <section id="workflow" className="px-6 py-28">
        <div className="mx-auto max-w-7xl">
          <SectionHeader
            badge="Cara Kerja"
            title="Alur kerja sederhana, hasil lebih terkontrol"
            description="Sistem dibuat agar tim dapat mengelola reminder dari tahap pembuatan template hingga monitoring pengiriman dengan proses yang jelas."
          />

          <div className="mt-16 grid gap-6 md:grid-cols-2 xl:grid-cols-4">
            {workflows.map((item, index) => (
              <motion.div
                key={item.title}
                initial={{ opacity: 0, y: 40 }}
                whileInView={{ opacity: 1, y: 0 }}
                viewport={{ once: true, margin: "-100px" }}
                transition={{ duration: 0.55, delay: index * 0.1 }}
                className="relative rounded-[32px] border border-slate-200 bg-white/75 p-8 shadow-lg backdrop-blur-xl dark:border-white/10 dark:bg-white/10"
              >
                <div className="mb-8 flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-blue-600 to-purple-600 text-xl font-black text-white shadow-lg shadow-blue-500/25">
                  {index + 1}
                </div>

                <h3 className="text-2xl font-black">{item.title}</h3>

                <p className="mt-4 leading-relaxed text-slate-600 dark:text-slate-300">
                  {item.description}
                </p>

                {index < workflows.length - 1 && (
                  <div className="absolute -right-4 top-1/2 hidden h-8 w-8 -translate-y-1/2 items-center justify-center rounded-full bg-blue-600 text-white xl:flex">
                    <ArrowRight className="h-4 w-4" />
                  </div>
                )}
              </motion.div>
            ))}
          </div>
        </div>
      </section>

      {/* ================= SERVICES ================= */}
      <section id="services" className="px-6 py-28">
        <div className="mx-auto max-w-7xl">
          <SectionHeader
            badge="Layanan Sistem"
            title="Komponen lengkap untuk operasional reminder"
            description="Setiap modul dibuat untuk membantu pengelolaan pesan, template, pengguna, jadwal, dan laporan agar proses reminder lebih rapi dan dapat dievaluasi."
          />

          <div className="mt-16 grid gap-8 md:grid-cols-2">
            {services.map((service, index) => {
              const Icon = service.icon;

              return (
                <motion.div
                  key={service.title}
                  initial={{ opacity: 0, y: 40 }}
                  whileInView={{ opacity: 1, y: 0 }}
                  viewport={{ once: true, margin: "-100px" }}
                  transition={{ duration: 0.55, delay: index * 0.1 }}
                  whileHover={{ y: -8 }}
                  className="group rounded-[32px] border border-slate-200 bg-white/75 p-8 shadow-xl backdrop-blur-xl dark:border-white/10 dark:bg-slate-900/60"
                >
                  <div className="flex flex-col gap-6 sm:flex-row">
                    <div className="flex h-16 w-16 shrink-0 items-center justify-center rounded-3xl bg-blue-500/10 text-blue-600 dark:text-blue-400">
                      <Icon className="h-8 w-8" />
                    </div>

                    <div>
                      <h3 className="text-2xl font-black">{service.title}</h3>

                      <p className="mt-4 leading-relaxed text-slate-600 dark:text-slate-300">
                        {service.description}
                      </p>

                      <div className="mt-6 inline-flex items-center gap-2 text-sm font-bold text-blue-600 dark:text-blue-400">
                        Pelajari modul
                        <ArrowRight className="h-4 w-4 transition group-hover:translate-x-1" />
                      </div>
                    </div>
                  </div>
                </motion.div>
              );
            })}
          </div>
        </div>
      </section>

      {/* ================= ABOUT ================= */}
      <section id="about" className="px-6 py-28">
        <div className="mx-auto grid max-w-7xl items-center gap-16 lg:grid-cols-2">
          <motion.div
            initial={{ opacity: 0, x: -45 }}
            whileInView={{ opacity: 1, x: 0 }}
            viewport={{ once: true, margin: "-100px" }}
            transition={{ duration: 0.7 }}
            className="relative"
          >
            <div className="absolute -left-8 -top-8 h-40 w-40 rounded-full bg-blue-500/20 blur-3xl" />

            <div className="relative overflow-hidden rounded-[36px] border border-slate-200 bg-white/70 p-4 shadow-2xl backdrop-blur-xl dark:border-white/10 dark:bg-white/10">
              <Image
                src="/images/banner3.png"
                alt="Tentang ReminderPro"
                width={720}
                height={560}
                className="rounded-[28px] object-cover"
              />
            </div>
          </motion.div>

          <motion.div
            initial={{ opacity: 0, x: 45 }}
            whileInView={{ opacity: 1, x: 0 }}
            viewport={{ once: true, margin: "-100px" }}
            transition={{ duration: 0.7 }}
            className="space-y-7"
          >
            <div className="inline-flex items-center gap-2 rounded-full border border-blue-500/20 bg-blue-500/10 px-4 py-2 text-sm font-bold text-blue-700 dark:text-blue-300">
              <Sparkles className="h-4 w-4" />
              Tentang ReminderPro
            </div>

            <h2 className="text-4xl font-black leading-tight md:text-5xl">
              Dibangun untuk membantu organisasi mengurangi pekerjaan manual
              berulang
            </h2>

            <p className="text-lg leading-relaxed text-slate-600 dark:text-slate-300">
              ReminderPro adalah platform reminder automation yang membantu
              pengelolaan notifikasi menjadi lebih terstruktur, efisien, dan
              mudah dipantau. Sistem ini cocok digunakan untuk layanan publik,
              rumah sakit, klinik, instansi, perusahaan, pendidikan, dan
              berbagai kebutuhan operasional yang membutuhkan pengingat
              terjadwal.
            </p>

            <div className="grid gap-4 sm:grid-cols-2">
              <InfoBox
                icon={<ShieldCheck className="h-7 w-7" />}
                title="Aman & Terkontrol"
                description="Setiap proses dapat dikembangkan dengan autentikasi, role, dan audit aktivitas."
              />

              <InfoBox
                icon={<Database className="h-7 w-7" />}
                title="Terintegrasi"
                description="Dapat dihubungkan dengan database, API, dan sistem internal yang sudah berjalan."
              />
            </div>
          </motion.div>
        </div>
      </section>

      {/* ================= CHANNELS ================= */}
      <section className="px-6 py-28">
        <div className="mx-auto max-w-7xl">
          <SectionHeader
            badge="Channel Notifikasi"
            title="Komunikasi lebih fleksibel melalui banyak channel"
            description="ReminderPro dapat dikembangkan untuk berbagai media pengiriman pesan sesuai kebutuhan bisnis dan operasional."
          />

          <div className="mt-16 grid gap-8 md:grid-cols-3">
            {channels.map((channel, index) => {
              const Icon = channel.icon;

              return (
                <motion.div
                  key={channel.title}
                  initial={{ opacity: 0, y: 40 }}
                  whileInView={{ opacity: 1, y: 0 }}
                  viewport={{ once: true, margin: "-100px" }}
                  transition={{ duration: 0.55, delay: index * 0.1 }}
                  whileHover={{ y: -10, rotate: index === 1 ? 1 : -1 }}
                  className="rounded-[32px] border border-slate-200 bg-white/75 p-8 text-center shadow-xl backdrop-blur-xl dark:border-white/10 dark:bg-white/10"
                >
                  <div className="mx-auto mb-6 flex h-16 w-16 items-center justify-center rounded-3xl bg-gradient-to-br from-blue-600 to-purple-600 text-white shadow-lg shadow-blue-500/25">
                    <Icon className="h-8 w-8" />
                  </div>

                  <h3 className="text-2xl font-black">{channel.title}</h3>

                  <p className="mt-4 leading-relaxed text-slate-600 dark:text-slate-300">
                    {channel.description}
                  </p>
                </motion.div>
              );
            })}
          </div>
        </div>
      </section>

      {/* ================= TESTIMONIAL ================= */}
      <section className="px-6 py-28">
        <div className="mx-auto max-w-7xl overflow-hidden rounded-[40px] border border-slate-200 bg-white/75 p-8 shadow-2xl backdrop-blur-xl dark:border-white/10 dark:bg-white/10 md:p-14">
          <div className="grid items-center gap-12 lg:grid-cols-[0.8fr_1.2fr]">
            <div>
              <div className="mb-6 inline-flex rounded-3xl bg-blue-500/10 p-5 text-blue-600 dark:text-blue-400">
                <BadgeCheck className="h-10 w-10" />
              </div>

              <h2 className="text-4xl font-black leading-tight md:text-5xl">
                Sistem reminder yang membantu pekerjaan lebih tertib
              </h2>
            </div>

            <div>
              <p className="text-xl leading-relaxed text-slate-600 dark:text-slate-300">
                “Dengan sistem reminder otomatis, proses follow-up menjadi lebih
                rapi, jadwal lebih terkontrol, dan tim tidak perlu lagi mengirim
                pesan secara manual satu per satu.”
              </p>

              <div className="mt-8 flex items-center gap-4">
                <div className="flex h-14 w-14 items-center justify-center rounded-2xl bg-gradient-to-br from-blue-600 to-purple-600 text-lg font-black text-white">
                  RP
                </div>

                <div>
                  <h4 className="font-black">ReminderPro System</h4>
                  <p className="text-sm text-slate-500 dark:text-slate-400">
                    Smart Automation Platform
                  </p>
                </div>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ================= CTA ================= */}
      <section id="contact" className="px-6 pb-32 pt-12">
        <div className="mx-auto max-w-7xl overflow-hidden rounded-[44px] bg-gradient-to-br from-slate-950 via-blue-950 to-purple-950 p-8 shadow-2xl dark:border dark:border-white/10 md:p-16">
          <div className="grid items-center gap-12 lg:grid-cols-2">
            <div className="space-y-6">
              <div className="inline-flex items-center gap-2 rounded-full bg-white/10 px-4 py-2 text-sm font-bold text-cyan-200">
                <Zap className="h-4 w-4" />
                Siap digunakan untuk kebutuhan operasional
              </div>

              <h2 className="text-4xl font-black leading-tight text-white md:text-6xl">
                Optimalkan pengiriman reminder dengan sistem otomatis
              </h2>

              <p className="max-w-xl text-lg leading-relaxed text-slate-300">
                Konsultasikan kebutuhan aplikasi reminder kamu sekarang.
                ReminderPro dapat dikembangkan sesuai workflow, channel pesan,
                dan kebutuhan integrasi sistem.
              </p>
            </div>

            <div className="flex flex-col gap-4 lg:items-end">
              <a
                href={whatsappUrl}
                target="_blank"
                rel="noopener noreferrer"
                className="group inline-flex w-full items-center justify-center gap-3 rounded-2xl bg-emerald-500 px-8 py-5 text-lg font-black text-white shadow-2xl shadow-emerald-500/20 transition hover:-translate-y-1 hover:bg-emerald-600 sm:w-auto"
              >
                <MessageCircle className="h-6 w-6" />
                Hubungi via WhatsApp
                <ArrowRight className="h-5 w-5 transition group-hover:translate-x-1" />
              </a>

              <button
                onClick={handleLogin}
                className="group inline-flex w-full items-center justify-center gap-3 rounded-2xl bg-white px-8 py-5 text-lg font-black text-slate-950 transition hover:-translate-y-1 sm:w-auto"
              >
                Masuk ke Aplikasi
                <ArrowRight className="h-5 w-5 transition group-hover:translate-x-1" />
              </button>

              <div className="mt-4 flex items-center gap-3 text-slate-300">
                <PhoneCall className="h-5 w-5 text-emerald-400" />
                <span className="font-semibold">0853-3211-21212</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ================= FOOTER ================= */}
      <footer className="border-t border-slate-200 px-6 py-10 dark:border-white/10">
        <div className="mx-auto flex max-w-7xl flex-col gap-8 md:flex-row md:items-center md:justify-between">
          <div className="flex items-center gap-3">
            <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-gradient-to-br from-blue-600 to-purple-600 text-white">
              <BellRing className="h-6 w-6" />
            </div>

            <div>
              <h3 className="font-black">ReminderPro</h3>
              <p className="text-sm text-slate-500 dark:text-slate-400">
                Smart Reminder & Notification Automation
              </p>
            </div>
          </div>

          <div className="flex flex-wrap gap-5 text-sm font-semibold text-slate-500 dark:text-slate-400">
            <a href="#features" className="hover:text-blue-600">
              Fitur
            </a>
            <a href="#workflow" className="hover:text-blue-600">
              Cara Kerja
            </a>
            <a href="#services" className="hover:text-blue-600">
              Layanan
            </a>
            <a href="#about" className="hover:text-blue-600">
              Tentang
            </a>
          </div>

          <p className="text-sm text-slate-500 dark:text-slate-400">
            © 2026 ReminderPro. All rights reserved.
          </p>
        </div>
      </footer>
    </main>
  );
}

function SectionHeader({
  badge,
  title,
  description,
}: {
  badge: string;
  title: string;
  description: string;
}) {
  return (
    <div className="mx-auto max-w-3xl text-center">
      <div className="mb-5 inline-flex items-center gap-2 rounded-full border border-blue-500/20 bg-blue-500/10 px-4 py-2 text-sm font-bold text-blue-700 dark:text-blue-300">
        <Sparkles className="h-4 w-4" />
        {badge}
      </div>

      <h2 className="text-4xl font-black leading-tight tracking-tight md:text-5xl">
        {title}
      </h2>

      <p className="mt-5 text-lg leading-relaxed text-slate-600 dark:text-slate-300">
        {description}
      </p>
    </div>
  );
}

function InfoBox({
  icon,
  title,
  description,
}: {
  icon: React.ReactNode;
  title: string;
  description: string;
}) {
  return (
    <div className="rounded-3xl border border-slate-200 bg-white/75 p-6 shadow-sm backdrop-blur-xl dark:border-white/10 dark:bg-white/10">
      <div className="mb-4 inline-flex rounded-2xl bg-blue-500/10 p-3 text-blue-600 dark:text-blue-400">
        {icon}
      </div>

      <h3 className="text-lg font-black">{title}</h3>

      <p className="mt-2 text-sm leading-relaxed text-slate-600 dark:text-slate-300">
        {description}
      </p>
    </div>
  );
}

import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone",
  poweredByHeader: false,
  experimental: {
    cpus: 1,
  },
  async redirects() {
    return [
      { source: "/", destination: "/home", permanent: false },
      { source: "/dashboard/contact", destination: "/dashboard/contacts", permanent: false },
      { source: "/dashboard/reminder", destination: "/dashboard/reminders", permanent: false },
      { source: "/dashboard/template_message", destination: "/dashboard/template-message", permanent: false },
      { source: "/dashboard/jenis_aplikasi", destination: "/dashboard/jenis-aplikasi", permanent: false },
      { source: "/dashboard/jenis_template", destination: "/dashboard/jenis-template", permanent: false },
      { source: "/dashboard/setting", destination: "/dashboard/settings", permanent: false },
    ];
  },
};

export default nextConfig;

"use client";

import { useState } from "react";
import Navbar from "@/components/NavbarDashboard";
import Sidebar from "@/components/SidebarDashboard";
import Footer from "@/components/FooterDashboard";

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [collapsed, setCollapsed] = useState(false);

  return (
    <div className="flex h-dvh overflow-hidden bg-gradient-to-br from-gray-50 via-white to-blue-50">
      {/* SIDEBAR */}
      <Sidebar
        open={sidebarOpen}
        collapsed={collapsed}
        onClose={() => setSidebarOpen(false)}
      />

      {/* RIGHT SIDE */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* NAVBAR */}
        <Navbar
          onToggleSidebar={() => {
            setSidebarOpen(!sidebarOpen);
            setCollapsed(!collapsed);
          }}
        />

        {/* CONTENT AREA */}
        <main className="flex-1 flex flex-col overflow-hidden">
          {/* SCROLL AREA (INI YANG FIX SCROLL) */}
          <div className="flex-1 overflow-y-auto p-6">{children}</div>

          <Footer />
        </main>
      </div>
    </div>
  );
}

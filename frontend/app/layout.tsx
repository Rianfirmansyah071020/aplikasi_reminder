import type { Metadata } from "next";
import type { CSSProperties, ReactNode } from "react";
import "./globals.css";
import { ThemeProvider } from "@/components/ThemeProvider";
import { UI_CONFIG } from "@/lib/ui-config";

export const metadata: Metadata = {
  title: "Manajemen Message",
  description: "Manajemen Message",
};

const rootStyle = {
  "--table-content-max-width": `${UI_CONFIG.tableContentMaxWidthPx}px`,
} as CSSProperties;

export default function RootLayout({
  children,
}: {
  children: ReactNode;
}) {
  return (
    <html
      lang="id"
      suppressHydrationWarning
      className="h-full antialiased"
    >
      <body className="min-h-screen overflow-y-auto scroll-smooth" style={rootStyle}>
        <ThemeProvider>{children}</ThemeProvider>
      </body>
    </html>
  );
}

import { redirect } from "next/navigation";

export default function Page() {
  // Untuk menghindari dua pola aktif, pengelolaan akun tetap disatukan dengan data petugas.
  // Route canonical disediakan agar link /dashboard/akun tetap aman.
  redirect("/dashboard/petugas");
}

"use client";

import { useEffect, useState } from "react";
import Swal from "sweetalert2";
import PageHeader from "@/components/ui/PageHeader";
import { getInstansi, getPetugas, getUser, loadSession, setSession } from "@/lib/auth";
import { authService } from "@/services/auth.service";
import { IdCard, KeyRound, Phone, Save, ShieldCheck, User } from "lucide-react";

type ProfileForm = {
  username: string;
  nama_petugas: string;
  nik_petugas: string;
  telepon_petugas: string;
};

type PasswordForm = {
  current_password: string;
  new_password: string;
  confirm_password: string;
};

const emptyPassword: PasswordForm = {
  current_password: "",
  new_password: "",
  confirm_password: "",
};

export default function ProfilePage() {
  const [user, setUser] = useState<any>(null);
  const [petugas, setPetugas] = useState<any>(null);
  const [instansi, setInstansi] = useState<any>(null);
  const [loading, setLoading] = useState(true);
  const [savingProfile, setSavingProfile] = useState(false);
  const [savingPassword, setSavingPassword] = useState(false);
  const [profileForm, setProfileForm] = useState<ProfileForm>({ username: "", nama_petugas: "", nik_petugas: "", telepon_petugas: "" });
  const [passwordForm, setPasswordForm] = useState<PasswordForm>(emptyPassword);

  const applySession = (session?: any) => {
    const activeUser = session?.user ?? getUser();
    const activePetugas = session?.petugas ?? getPetugas();
    const activeInstansi = session?.instansi ?? getInstansi();
    setUser(activeUser);
    setPetugas(activePetugas);
    setInstansi(activeInstansi);
    setProfileForm({
      username: activeUser?.username || "",
      nama_petugas: activePetugas?.nama_petugas || "",
      nik_petugas: activePetugas?.nik_petugas || "",
      telepon_petugas: activePetugas?.telepon_petugas || "",
    });
  };

  useEffect(() => {
    const init = async () => {
      setLoading(true);
      const session = await loadSession(true);
      applySession(session);
      setLoading(false);
    };
    void init();

    const listener = (event: Event) => applySession((event as CustomEvent).detail);
    window.addEventListener("auth:session", listener as EventListener);
    return () => window.removeEventListener("auth:session", listener as EventListener);
  }, []);

  const saveProfile = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!profileForm.username.trim() || !profileForm.nama_petugas.trim()) {
      Swal.fire("Lengkapi data", "Username dan nama wajib diisi", "warning");
      return;
    }
    try {
      setSavingProfile(true);
      const res = await authService.updateProfile(profileForm);
      setSession(res.data ?? null);
      applySession(res.data);
      Swal.fire("Berhasil", "Profil berhasil diperbarui", "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal memperbarui profil";
      Swal.fire("Gagal", message, "error");
    } finally {
      setSavingProfile(false);
    }
  };

  const savePassword = async (event: React.FormEvent) => {
    event.preventDefault();
    if (!passwordForm.current_password || !passwordForm.new_password) {
      Swal.fire("Lengkapi data", "Password lama dan password baru wajib diisi", "warning");
      return;
    }
    if (passwordForm.new_password.length < 6) {
      Swal.fire("Password terlalu pendek", "Password baru minimal 6 karakter", "warning");
      return;
    }
    if (passwordForm.new_password !== passwordForm.confirm_password) {
      Swal.fire("Konfirmasi tidak cocok", "Konfirmasi password baru tidak sama", "warning");
      return;
    }
    try {
      setSavingPassword(true);
      await authService.changePassword({ current_password: passwordForm.current_password, new_password: passwordForm.new_password });
      setPasswordForm(emptyPassword);
      Swal.fire("Berhasil", "Password berhasil diperbarui", "success");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Gagal mengubah password";
      Swal.fire("Gagal", message, "error");
    } finally {
      setSavingPassword(false);
    }
  };

  return (
    <main className="premium-page space-y-6">
      <PageHeader title="Profil & Akun Saya" subtitle="Edit identitas petugas, username login, dan password akun yang sedang aktif." />

      <section className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
        <InfoCard icon={<User size={18} />} label="Username" value={user?.username || "-"} />
        <InfoCard icon={<ShieldCheck size={18} />} label="Role" value={user?.level || "-"} />
        <InfoCard icon={<IdCard size={18} />} label="Instansi" value={instansi?.nama_instansi || "-"} />
        <InfoCard icon={<Phone size={18} />} label="Telepon" value={petugas?.telepon_petugas || "-"} />
      </section>

      <section className="grid grid-cols-1 gap-5 xl:grid-cols-[1.1fr_0.9fr]">
        <form onSubmit={saveProfile} className="premium-card rounded-[1.6rem] p-6 space-y-4">
          <div>
            <h2 className="text-xl font-black text-slate-950">Edit Profil</h2>
            <p className="text-sm text-slate-500">Perubahan profil langsung memperbarui session frontend setelah berhasil disimpan.</p>
          </div>

          <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
            <Field label="Username" value={profileForm.username} onChange={(value) => setProfileForm((prev) => ({ ...prev, username: value }))} disabled={loading} />
            <Field label="Nama Petugas" value={profileForm.nama_petugas} onChange={(value) => setProfileForm((prev) => ({ ...prev, nama_petugas: value }))} disabled={loading} />
            <Field label="NIK / ID Petugas" value={profileForm.nik_petugas} onChange={(value) => setProfileForm((prev) => ({ ...prev, nik_petugas: value }))} disabled={loading} />
            <Field label="No. HP" value={profileForm.telepon_petugas} onChange={(value) => setProfileForm((prev) => ({ ...prev, telepon_petugas: value }))} disabled={loading} />
          </div>

          <button disabled={savingProfile || loading} className="premium-button-primary disabled:opacity-60">
            <Save size={16} /> {savingProfile ? "Menyimpan..." : "Simpan Profil"}
          </button>
        </form>

        <form onSubmit={savePassword} className="premium-card rounded-[1.6rem] p-6 space-y-4">
          <div>
            <h2 className="text-xl font-black text-slate-950">Ubah Password</h2>
            <p className="text-sm text-slate-500">Gunakan password kuat dan jangan bagikan akses akun.</p>
          </div>

          <Field label="Password Lama" type="password" value={passwordForm.current_password} onChange={(value) => setPasswordForm((prev) => ({ ...prev, current_password: value }))} />
          <Field label="Password Baru" type="password" value={passwordForm.new_password} onChange={(value) => setPasswordForm((prev) => ({ ...prev, new_password: value }))} />
          <Field label="Konfirmasi Password Baru" type="password" value={passwordForm.confirm_password} onChange={(value) => setPasswordForm((prev) => ({ ...prev, confirm_password: value }))} />

          <button disabled={savingPassword} className="premium-button-secondary w-full disabled:opacity-60">
            <KeyRound size={16} /> {savingPassword ? "Memproses..." : "Ubah Password"}
          </button>
        </form>
      </section>
    </main>
  );
}

function Field({ label, value, onChange, type = "text", disabled = false }: { label: string; value: string; onChange: (value: string) => void; type?: string; disabled?: boolean }) {
  return (
    <label className="block space-y-1 text-sm font-bold text-slate-700">
      <span>{label}</span>
      <input type={type} value={value} disabled={disabled} onChange={(e) => onChange(e.target.value)} className="input-premium w-full disabled:cursor-not-allowed disabled:opacity-60" />
    </label>
  );
}

function InfoCard({ icon, label, value }: { icon: React.ReactNode; label: string; value: string }) {
  return (
    <div className="premium-card rounded-[1.3rem] p-5">
      <div className="mb-3 inline-flex rounded-2xl bg-slate-950 p-3 text-white">{icon}</div>
      <p className="text-xs font-black uppercase tracking-wide text-slate-500">{label}</p>
      <p className="mt-1 truncate text-lg font-black text-slate-950">{value}</p>
    </div>
  );
}

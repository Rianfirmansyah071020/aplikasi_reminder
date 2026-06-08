"use client";

import { useEffect, useMemo, useState } from "react";

import IconButton from "@/components/ui/IconButton";
import { notifyError } from "@/lib/error";
import { AccessService, Role } from "@/services/access.service";
import { AkunForm } from "@/types/akun";
import { Save, Search } from "lucide-react";

type Props = {
  id_petugas: number;
  instansi_id: number;
  initialData?: Partial<AkunForm> & { roles?: Role[]; role_ids?: number[] };
  onSubmit: (data: AkunForm) => void | Promise<void>;
};

export default function FormAkun({
  id_petugas,
  instansi_id,
  initialData,
  onSubmit,
}: Props) {
  const [roles, setRoles] = useState<Role[]>([]);
  const [roleSearch, setRoleSearch] = useState("");
  const [rolesTouched, setRolesTouched] = useState(false);
  const [loadingRole, setLoadingRole] = useState(false);
  const [form, setForm] = useState<AkunForm>({
    id_petugas: id_petugas ?? 0,
    instansi_id: instansi_id ?? 0,
    username: "",
    password: "",
    role_ids: [],
  });

  useEffect(() => {
    let mounted = true;
    setLoadingRole(true);
    AccessService.roles({ page: 1, limit: 100 })
      .then((data) => {
        if (!mounted) return;
        const safeRoles = Array.isArray(data) ? data : [];
        setRoles(safeRoles.filter((role) => role.is_active));
      })
      .catch((error) => {
        if (!mounted) return;
        setRoles([]);
        notifyError(error, "Gagal memuat role akun");
      })
      .finally(() => mounted && setLoadingRole(false));
    return () => {
      mounted = false;
    };
  }, []);

  useEffect(() => {
    const selectedRoleIds = initialData?.role_ids ?? initialData?.roles?.map((role) => role.id) ?? [];
    setForm({
      id_petugas: id_petugas ?? 0,
      instansi_id: instansi_id ?? 0,
      username: initialData?.username ?? "",
      password: "",
      role_ids: selectedRoleIds,
    });
    setRolesTouched(false);
    setRoleSearch("");
  }, [id_petugas, instansi_id, initialData]);

  const selectedRoleNames = useMemo(() => {
    const selected = new Set(form.role_ids ?? []);
    return roles.filter((role) => selected.has(role.id)).map((role) => role.name);
  }, [form.role_ids, roles]);

  const filteredRoles = useMemo(() => {
    const q = roleSearch.trim().toLowerCase();
    if (!q) return roles;
    return roles.filter((role) =>
      [role.name, role.code, role.scope, role.description]
        .filter(Boolean)
        .join(" ")
        .toLowerCase()
        .includes(q),
    );
  }, [roleSearch, roles]);

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setForm((prev) => ({ ...prev, [name]: value }));
  };

  const toggleRole = (roleId: number) => {
    setRolesTouched(true);
    setForm((prev) => {
      const current = prev.role_ids ?? [];
      return {
        ...prev,
        role_ids: current.includes(roleId)
          ? current.filter((id) => id !== roleId)
          : [...current, roleId],
      };
    });
  };

  const handleSubmit = async (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const payload: AkunForm = {
      ...form,
      id_petugas,
      instansi_id,
    };

    if (initialData && !rolesTouched) {
      delete payload.role_ids;
    }

    await onSubmit(payload);
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-6 text-slate-900" suppressHydrationWarning>
      <div className="rounded-3xl border border-blue-100 bg-gradient-to-br from-blue-50 via-white to-violet-50 p-5">
        <p className="text-xs font-black uppercase tracking-[0.22em] text-blue-600">Akses User</p>
        <h2 className="mt-2 text-xl font-black text-slate-950">{initialData ? "Edit Akun Petugas" : "Buat Akun Petugas"}</h2>
        <p className="mt-1 text-sm leading-relaxed text-slate-500">
          Akun ini dipakai untuk login dashboard. Role menentukan menu, permission, dan batas akses data per instansi.
        </p>
      </div>

      <div className="grid grid-cols-1 gap-4 md:grid-cols-2">
        <div className="flex flex-col gap-1">
          <label className="text-sm font-bold text-slate-700">Username</label>
          <input
            type="text"
            name="username"
            value={form.username}
            onChange={handleChange}
            placeholder="Contoh: admin_rsud"
            suppressHydrationWarning
            spellCheck={false}
            className="premium-input px-3 py-3 text-sm"
          />
          <p className="text-xs text-slate-500">Gunakan username unik, tanpa spasi, mudah diingat oleh petugas.</p>
        </div>

        <div className="flex flex-col gap-1">
          <label className="text-sm font-bold text-slate-700">Password</label>
          <input
            type="password"
            name="password"
            value={form.password}
            onChange={handleChange}
            placeholder={initialData ? "Kosongkan jika tidak diubah" : "Minimal 6 karakter"}
            autoComplete="new-password"
            className="premium-input px-3 py-3 text-sm"
          />
          <p className="text-xs text-slate-500">Saat edit, password boleh dikosongkan agar password lama tetap digunakan.</p>
        </div>
      </div>

      <div className="space-y-2">
        <div>
          <label className="text-sm font-bold text-slate-700">Role Akun</label>
          <p className="text-xs leading-relaxed text-slate-500">
            Role sekarang bisa dicari. Pilih satu atau beberapa role sesuai tugas user. Jika kosong saat membuat akun, backend memberi default Petugas.
          </p>
        </div>

        <div className="macbook-panel rounded-2xl p-3">
          <div className="mb-3 flex items-center gap-2 rounded-xl border border-slate-200 bg-white/90 px-3 py-2">
            <Search size={16} className="text-slate-400" />
            <input
              value={roleSearch}
              onChange={(event) => setRoleSearch(event.target.value)}
              placeholder="Cari role: admin, petugas, viewer..."
              className="w-full bg-transparent text-sm text-slate-900 outline-none placeholder:text-slate-400"
            />
          </div>

          <div className="max-h-64 space-y-2 overflow-y-auto">
            {loadingRole ? (
              <div className="rounded-xl border border-dashed border-slate-300 bg-white p-3 text-sm text-slate-500">Memuat role...</div>
            ) : filteredRoles.length === 0 ? (
              <div className="rounded-xl border border-dashed border-slate-300 bg-white p-3 text-sm text-slate-500">
                Role tidak ditemukan. Pastikan endpoint <b>/api/access/roles</b> aktif dan user punya permission role.list.
              </div>
            ) : (
              filteredRoles.map((role) => {
                const active = form.role_ids?.includes(role.id) ?? false;
                return (
                  <label
                    key={role.id}
                    className={`permission-checkbox-card cursor-pointer ${active ? "border-blue-300 bg-blue-50" : ""}`}
                  >
                    <input
                      type="checkbox"
                      checked={active}
                      onChange={() => toggleRole(role.id)}
                      className="permission-checkbox"
                    />
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-bold text-slate-900">{role.name}</span>
                      <span className="text-xs text-slate-500">{role.code} · {role.scope}</span>
                      {role.description ? <span className="mt-1 line-clamp-2 block text-xs text-slate-400">{role.description}</span> : null}
                    </span>
                  </label>
                );
              })
            )}
          </div>
        </div>
        <p className="text-xs text-slate-500">
          Role dipilih: {selectedRoleNames.length ? selectedRoleNames.join(", ") : "default Petugas"}
        </p>
      </div>

      <div className="flex justify-end border-t border-slate-100 pt-4">
        <IconButton type="submit" label="Simpan akun" icon={<Save size={18} />} variant="primary" />
      </div>
    </form>
  );
}

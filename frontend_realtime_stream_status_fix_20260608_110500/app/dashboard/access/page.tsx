"use client";

import PageHeader from "@/components/ui/PageHeader";
import SearchableSelect from "@/components/ui/SearchableSelect";
import IconButton from "@/components/ui/IconButton";
import { DataTableShell, EmptyTableRow, LoadingTableRow, Pagination, StatusBadge } from "@/components/ui/DataTable";
import { notifyError, notifySuccess } from "@/lib/error";
import {
  AccessService,
  AccountRoleSummary,
  Permission,
  Role,
  RolePermission,
  RolePayload,
} from "@/services/access.service";
import {
  CheckCircle2,
  ChevronDown,
  CircleOff,
  KeyRound,
  Layers3,
  ListChecks,
  Pencil,
  Plus,
  RefreshCcw,
  RotateCcw,
  Save,
  ShieldCheck,
  Trash2,
  UserCog,
  UsersRound,
  XCircle,
} from "lucide-react";
import { FormEvent, ReactNode, useCallback, useEffect, useMemo, useState } from "react";
import { useDatabaseRealtime } from "@/hooks/useDatabaseRealtime";

type TabKey = "roles" | "permissions" | "accounts";

const emptyMeta = { page: 1, limit: 10, total: 0, pages: 1, total_page: 1 };

export default function AccessPage() {
  const [tab, setTab] = useState<TabKey>("roles");
  const [roles, setRoles] = useState<Role[]>([]);
  const [permissions, setPermissions] = useState<Permission[]>([]);
  const [rolePermissions, setRolePermissions] = useState<RolePermission[]>([]);
  const [accounts, setAccounts] = useState<AccountRoleSummary[]>([]);
  const [accountMeta, setAccountMeta] = useState(emptyMeta);
  const [accountSearch, setAccountSearch] = useState("");
  const [myPermissions, setMyPermissions] = useState<string[]>([]);
  const [level, setLevel] = useState("");
  const [selectedRoleId, setSelectedRoleId] = useState<number | null>(null);
  const [checkedPermissionIds, setCheckedPermissionIds] = useState<number[]>([]);
  const [selectedAccountId, setSelectedAccountId] = useState<number | null>(null);
  const [accountRoleIds, setAccountRoleIds] = useState<number[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [roleForm, setRoleForm] = useState<RolePayload>({ code: "", name: "", scope: "tenant", description: "", is_active: true });
  const [editingRoleId, setEditingRoleId] = useState<number | null>(null);

  const selectedRole = roles.find((role) => role.id === selectedRoleId) ?? null;
  const selectedAccount = accounts.find((account) => account.akun_id === selectedAccountId) ?? null;

  const groupedPermissions = useMemo(() => {
    return permissions.reduce<Record<string, Permission[]>>((acc, item) => {
      acc[item.module] = acc[item.module] || [];
      acc[item.module].push(item);
      return acc;
    }, {});
  }, [permissions]);

  const groupedRolePermissions = useMemo(() => {
    return rolePermissions.reduce<Record<string, RolePermission[]>>((acc, item) => {
      acc[item.module] = acc[item.module] || [];
      acc[item.module].push(item);
      return acc;
    }, {});
  }, [rolePermissions]);

  const loadRolePermissions = useCallback(async (roleId: number) => {
    const matrix = await AccessService.rolePermissions(roleId);
    setRolePermissions(matrix);
    setCheckedPermissionIds(matrix.filter((item) => item.is_allowed).map((item) => item.permission_id));
  }, []);

  const loadAccounts = useCallback(async (page = 1, search = accountSearch) => {
    const accountData = await AccessService.accountRoles({ page, limit: 10, search });
    const nextAccounts = accountData.data ?? [];
    setAccounts(nextAccounts);
    setAccountMeta({ ...emptyMeta, ...(accountData.meta ?? {}) });

    const stillSelected = nextAccounts.find((account) => account.akun_id === selectedAccountId) ?? null;
    const fallback = stillSelected ?? nextAccounts[0] ?? null;
    setSelectedAccountId(fallback?.akun_id ?? null);
    setAccountRoleIds(fallback?.roles?.map((role) => role.id) ?? []);
  }, [accountSearch, selectedAccountId]);

  const loadData = useCallback(async () => {
    try {
      setLoading(true);
      const [me, roleData, permissionData] = await Promise.all([
        AccessService.me(),
        AccessService.roles({ page: 1, limit: 100 }),
        AccessService.permissions({ page: 1, limit: 300 }),
      ]);
      setLevel(me.level);
      setMyPermissions(me.permissions ?? []);
      setRoles(roleData ?? []);
      setPermissions(permissionData ?? []);

      const firstRoleId = selectedRoleId ?? roleData?.[0]?.id ?? null;
      setSelectedRoleId(firstRoleId);
      if (firstRoleId) await loadRolePermissions(firstRoleId);
      await loadAccounts(1, accountSearch);
    } catch (error) {
      notifyError(error, "Gagal memuat data akses");
    } finally {
      setLoading(false);
    }
  }, [accountSearch, loadAccounts, loadRolePermissions, selectedRoleId]);

  useEffect(() => {
    void loadData();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const changeRole = async (roleId: number) => {
    try {
      setSelectedRoleId(roleId);
      await loadRolePermissions(roleId);
    } catch (error) {
      notifyError(error, "Gagal memuat permission role");
    }
  };

  const togglePermission = (permissionId: number) => {
    setCheckedPermissionIds((current) =>
      current.includes(permissionId)
        ? current.filter((id) => id !== permissionId)
        : [...current, permissionId],
    );
  };

  const setModulePermissions = (items: RolePermission[], shouldCheck: boolean) => {
    const ids = items.map((item) => item.permission_id);
    setCheckedPermissionIds((current) => {
      if (shouldCheck) return Array.from(new Set([...current, ...ids]));
      return current.filter((id) => !ids.includes(id));
    });
  };

  const savePermissions = async () => {
    if (!selectedRoleId) return;
    try {
      setSaving(true);
      await AccessService.updateRolePermissions(selectedRoleId, checkedPermissionIds);
      await loadRolePermissions(selectedRoleId);
      notifySuccess("Permission role berhasil diperbarui");
    } catch (error) {
      notifyError(error, "Gagal menyimpan permission role");
    } finally {
      setSaving(false);
    }
  };

  const submitRole = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    try {
      setSaving(true);
      const payload: RolePayload = {
        ...roleForm,
        code: roleForm.code.trim(),
        name: roleForm.name.trim(),
        description: roleForm.description?.trim() || "",
      };
      if (editingRoleId) {
        await AccessService.updateRole(editingRoleId, payload);
        notifySuccess("Role berhasil diperbarui");
      } else {
        await AccessService.createRole(payload);
        notifySuccess("Role khusus berhasil dibuat");
      }
      resetRoleForm();
      await loadData();
    } catch (error) {
      notifyError(error, "Gagal menyimpan role");
    } finally {
      setSaving(false);
    }
  };

  const editRole = (role: Role) => {
    setEditingRoleId(role.id);
    setRoleForm({
      code: role.code,
      name: role.name,
      scope: (role.scope || "tenant") as RolePayload["scope"],
      description: role.description || "",
      is_active: Boolean(role.is_active),
    });
    setTab("roles");
  };

  const resetRoleForm = () => {
    setEditingRoleId(null);
    setRoleForm({ code: "", name: "", scope: "tenant", description: "", is_active: true });
  };

  const deleteRole = async (role: Role) => {
    if (role.is_system) {
      notifyError(new Error("Role system tidak boleh dihapus"));
      return;
    }
    if (!window.confirm(`Hapus role ${role.name}?`)) return;
    try {
      await AccessService.deleteRole(role.id);
      notifySuccess("Role berhasil dihapus");
      await loadData();
    } catch (error) {
      notifyError(error, "Gagal menghapus role");
    }
  };

  const selectAccount = (account: AccountRoleSummary) => {
    setSelectedAccountId(account.akun_id);
    setAccountRoleIds(account.roles?.map((role) => role.id) ?? []);
  };

  const toggleAccountRole = (roleId: number) => {
    setAccountRoleIds((current) =>
      current.includes(roleId) ? current.filter((id) => id !== roleId) : [...current, roleId],
    );
  };

  const saveAccountRoles = async () => {
    if (!selectedAccountId) return;
    try {
      setSaving(true);
      await AccessService.updateAccountRoles(selectedAccountId, accountRoleIds);
      await loadAccounts(accountMeta.page, accountSearch);
      notifySuccess("Role akun berhasil diperbarui");
    } catch (error) {
      notifyError(error, "Gagal menyimpan role akun");
    } finally {
      setSaving(false);
    }
  };

  useDatabaseRealtime(() => {
    void loadData();
  }, { modules: ["access", "akun", "roles", "permissions"] });

  return (
    <main className="premium-page space-y-6 p-4 md:p-6">
      <PageHeader
        title="Manajemen Akses"
        subtitle="Kelola role, permission checkbox per module, dan mapping role akun dengan tampilan light-only MacBook style."
        actions={
          <>
            <IconButton label="Muat ulang akses" icon={<RefreshCcw size={17} className={loading ? "animate-spin" : ""} />} onClick={() => void loadData()} disabled={loading} variant="secondary" />
            {tab === "permissions" ? <IconButton label="Simpan permission role" icon={<Save size={17} />} onClick={savePermissions} disabled={saving || !selectedRoleId} variant="primary" /> : null}
            {tab === "accounts" ? <IconButton label="Simpan mapping role akun" icon={<Save size={17} />} onClick={saveAccountRoles} disabled={saving || !selectedAccountId} variant="primary" /> : null}
          </>
        }
      />

      <section className="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
        <SummaryCard icon={<ShieldCheck size={22} />} label="Role login" value={level || "-"} />
        <SummaryCard icon={<KeyRound size={22} />} label="Total role" value={roles.length.toString()} />
        <SummaryCard icon={<UserCog size={22} />} label="Permission" value={permissions.length.toString()} />
        <SummaryCard icon={<UsersRound size={22} />} label="Akses efektif" value={myPermissions.includes("*") ? "Full" : `${myPermissions.length} izin`} />
      </section>

      <div className="macbook-card flex flex-wrap gap-2 rounded-[1.5rem] p-2">
        <TabButton label="Tabel Role" icon={<KeyRound size={18} />} active={tab === "roles"} onClick={() => setTab("roles")} />
        <TabButton label="Permission Role" icon={<ListChecks size={18} />} active={tab === "permissions"} onClick={() => setTab("permissions")} />
        <TabButton label="Mapping Akun" icon={<UsersRound size={18} />} active={tab === "accounts"} onClick={() => setTab("accounts")} />
      </div>

      {tab === "roles" ? (
        <section className="grid grid-cols-1 gap-5 xl:grid-cols-12">
          <div className="xl:col-span-8">
            <DataTableShell title="Tabel Role" subtitle="Role system dilindungi. Role khusus dapat dibuat untuk kebutuhan instansi dan operasional.">
              <table className="datatable-table datatable-bootstrap">
                <thead>
                  <tr>
                    <th className="min-w-[220px]">Role</th>
                    <th className="min-w-[160px]">Kode</th>
                    <th className="min-w-[120px]">Scope</th>
                    <th className="min-w-[120px]">Status</th>
                    <th className="min-w-[220px]">Keterangan</th>
                    <th className="min-w-[120px] text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {loading ? <LoadingTableRow colSpan={6} /> : roles.length === 0 ? <EmptyTableRow colSpan={6} /> : roles.map((role) => (
                    <tr key={role.id}>
                      <td className="datatable-cell-wrap font-black text-slate-900">{role.name}</td>
                      <td className="datatable-cell-wrap"><Badge>{role.code}</Badge></td>
                      <td className="capitalize text-slate-600">{role.scope}</td>
                      <td><StatusBadge status={role.is_active ? 1 : 0} /></td>
                      <td className="datatable-cell-wrap text-slate-500">{role.description || "-"}</td>
                      <td>
                        <div className="flex justify-end gap-2">
                          <IconButton label="Edit role" icon={<Pencil size={15} />} onClick={() => editRole(role)} variant="warning" />
                          <IconButton label={role.is_system ? "Role system tidak dapat dihapus" : "Hapus role"} icon={<Trash2 size={15} />} onClick={() => void deleteRole(role)} disabled={role.is_system} variant="danger" />
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </DataTableShell>
          </div>

          <div className="xl:col-span-4">
            <form onSubmit={submitRole} className="macbook-card space-y-4 rounded-[1.5rem] p-5">
              <div className="flex items-start gap-3">
                <div className="rounded-2xl bg-blue-600 p-3 text-white shadow-lg"><ShieldCheck size={19} /></div>
                <div>
                  <p className="text-xs font-black uppercase tracking-[0.2em] text-blue-600">Role Form</p>
                  <h2 className="mt-1 text-xl font-black text-slate-950">{editingRoleId ? "Edit Role" : "Tambah Role"}</h2>
                </div>
              </div>
              <Input label="Kode role" value={roleForm.code} onChange={(value) => setRoleForm((s) => ({ ...s, code: value }))} placeholder="operator_cabang" />
              <Input label="Nama role" value={roleForm.name} onChange={(value) => setRoleForm((s) => ({ ...s, name: value }))} placeholder="Operator Cabang" />
              <SearchableSelect
                label="Scope"
                value={roleForm.scope}
                onChange={(value) => setRoleForm((s) => ({ ...s, scope: String(value || "tenant") as RolePayload["scope"] }))}
                options={[
                  { value: "tenant", label: "Tenant / Instansi", description: "Role hanya digunakan dalam satu instansi." },
                  { value: "system", label: "System", description: "Role level sistem, gunakan hanya untuk admin aplikasi." },
                ]}
                placeholder="Pilih scope role"
                searchPlaceholder="Cari scope..."
                allowClear={false}
              />
              <label className="space-y-1 text-sm font-semibold text-slate-700">
                <span>Deskripsi</span>
                <textarea className="premium-input min-h-24 p-3" value={roleForm.description} onChange={(event) => setRoleForm((s) => ({ ...s, description: event.target.value }))} />
              </label>
              <label className="permission-checkbox-card cursor-pointer">
                <input className="permission-checkbox" type="checkbox" checked={Boolean(roleForm.is_active)} onChange={(event) => setRoleForm((s) => ({ ...s, is_active: event.target.checked }))} />
                <span><b className="block text-slate-900">Role aktif</b><span className="text-xs text-slate-500">Role dapat dipakai pada akun.</span></span>
              </label>
              <div className="flex gap-2">
                <IconButton label={editingRoleId ? "Update role" : "Simpan role"} icon={editingRoleId ? <Save size={17} /> : <Plus size={17} />} type="submit" disabled={saving} variant="primary" />
                <IconButton label="Reset form role" icon={<RotateCcw size={17} />} onClick={resetRoleForm} variant="ghost" />
              </div>
            </form>
          </div>
        </section>
      ) : null}

      {tab === "permissions" ? (
        <section className="grid grid-cols-1 gap-5 xl:grid-cols-12">
          <div className="xl:col-span-4">
            <DataTableShell title="Pilih Role" subtitle="Pilih role untuk membuka matrix permission checkbox.">
              <table className="datatable-table datatable-bootstrap">
                <thead>
                  <tr>
                    <th className="min-w-[220px]">Role</th>
                    <th className="min-w-[120px]">Status</th>
                    <th className="w-20 text-right">Pilih</th>
                  </tr>
                </thead>
                <tbody>
                  {loading ? <LoadingTableRow colSpan={3} /> : roles.length === 0 ? <EmptyTableRow colSpan={3} /> : roles.map((role) => (
                    <tr key={role.id} className={selectedRoleId === role.id ? "bg-blue-50/80" : ""}>
                      <td className="datatable-cell-wrap">
                        <b className="block text-slate-900">{role.name}</b>
                        <span className="text-xs text-slate-500">{role.code}</span>
                      </td>
                      <td><StatusBadge status={role.is_active ? 1 : 0} /></td>
                      <td className="text-right">
                        <IconButton label={`Pilih role ${role.name}`} icon={selectedRoleId === role.id ? <CheckCircle2 size={16} /> : <CircleOff size={16} />} onClick={() => void changeRole(role.id)} variant={selectedRoleId === role.id ? "primary" : "ghost"} />
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </DataTableShell>
          </div>

          <div className="xl:col-span-8">
            <div className="macbook-card rounded-[1.5rem] p-5">
              <div className="mb-4 flex flex-col gap-2 md:flex-row md:items-center md:justify-between">
                <div>
                  <h2 className="text-xl font-black text-slate-950">Permission {selectedRole?.name ?? "Role"}</h2>
                  <p className="text-sm text-slate-500">Centang permission yang diberikan. Setiap modul dikelompokkan dalam dropdown yang bisa ditutup.</p>
                </div>
                <span className="rounded-full bg-blue-50 px-3 py-1 text-xs font-black text-blue-700">
                  {checkedPermissionIds.length}/{rolePermissions.length} aktif
                </span>
              </div>

              {loading ? (
                <div className="rounded-2xl border border-dashed border-slate-300 p-8 text-center text-sm text-slate-400">Memuat permission...</div>
              ) : rolePermissions.length === 0 ? (
                <div className="rounded-2xl border border-dashed border-slate-300 p-8 text-center text-sm text-slate-400">Tidak ada permission</div>
              ) : (
                <div className="space-y-3">
                  {(Object.entries(groupedRolePermissions) as [string, RolePermission[]][]).map(([module, items], index) => {
                    const activeCount = items.filter((item) => checkedPermissionIds.includes(item.permission_id)).length;
                    const allActive = activeCount === items.length;
                    return (
                      <details key={module} className="group overflow-hidden rounded-[1.25rem] border border-slate-200 bg-white/80" open={index === 0}>
                        <summary className="flex cursor-pointer list-none items-center justify-between gap-3 bg-slate-50 px-4 py-3">
                          <div className="flex min-w-0 items-center gap-2">
                            <ChevronDown size={16} className="shrink-0 transition group-open:rotate-180" />
                            <span className="truncate font-black capitalize text-slate-900">{module}</span>
                          </div>
                          <div className="flex items-center gap-2">
                            <span className="rounded-full bg-white px-2.5 py-1 text-xs font-black text-slate-500">{activeCount}/{items.length}</span>
                            <IconButton label={allActive ? `Nonaktifkan semua permission ${module}` : `Aktifkan semua permission ${module}`} icon={allActive ? <XCircle size={15} /> : <CheckCircle2 size={15} />} onClick={(event) => { event.preventDefault(); event.stopPropagation(); setModulePermissions(items, !allActive); }} variant={allActive ? "danger" : "success"} />
                          </div>
                        </summary>
                        <div className="grid grid-cols-1 gap-3 p-4 md:grid-cols-2">
                          {items.map((item) => {
                            const active = checkedPermissionIds.includes(item.permission_id);
                            return (
                              <label key={item.permission_id} className="permission-checkbox-card cursor-pointer">
                                <input className="permission-checkbox" type="checkbox" checked={active} onChange={() => togglePermission(item.permission_id)} />
                                <span className="min-w-0">
                                  <span className="datatable-cell-wrap block font-bold text-slate-900">{item.name}</span>
                                  <span className="mt-1 block break-words text-xs text-slate-500">{item.code}</span>
                                  <span className="mt-2 inline-flex rounded-full bg-slate-100 px-2 py-1 text-[0.68rem] font-black uppercase text-slate-500">{item.action}</span>
                                </span>
                              </label>
                            );
                          })}
                        </div>
                      </details>
                    );
                  })}
                </div>
              )}
            </div>
          </div>
        </section>
      ) : null}

      {tab === "accounts" ? (
        <section className="grid grid-cols-1 gap-5 xl:grid-cols-12">
          <div className="xl:col-span-8">
            <DataTableShell
              title="Mapping Role Akun"
              subtitle="Pilih akun, lalu centang role yang dimiliki akun tersebut."
              toolbar={
                <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-center">
                  <input className="premium-input h-10 w-full px-3 sm:w-64" value={accountSearch} onChange={(event) => setAccountSearch(event.target.value)} placeholder="Cari akun..." />
                  <IconButton label="Cari akun" icon={<RefreshCcw size={16} />} onClick={() => void loadAccounts(1, accountSearch)} variant="ghost" />
                </div>
              }
              footer={<Pagination page={accountMeta.page} limit={accountMeta.limit} total={accountMeta.total} totalPage={accountMeta.total_page || accountMeta.pages || 1} onChange={(nextPage) => void loadAccounts(nextPage, accountSearch)} />}
            >
              <table className="datatable-table datatable-bootstrap">
                <thead>
                  <tr>
                    <th className="min-w-[200px]">Akun</th>
                    <th className="min-w-[140px]">Role Utama</th>
                    <th className="min-w-[180px]">Instansi</th>
                    <th className="min-w-[220px]">Role Aktif</th>
                    <th className="w-20 text-right">Pilih</th>
                  </tr>
                </thead>
                <tbody>
                  {loading ? <LoadingTableRow colSpan={5} /> : accounts.length === 0 ? <EmptyTableRow colSpan={5} /> : accounts.map((account) => (
                    <tr key={account.akun_id} className={selectedAccountId === account.akun_id ? "bg-blue-50/80" : ""}>
                      <td className="datatable-cell-wrap font-bold text-slate-900">{account.username}</td>
                      <td><Badge>{account.level}</Badge></td>
                      <td className="datatable-cell-wrap text-slate-600">{getAccountInstansiLabel(account)}</td>
                      <td>
                        <div className="flex flex-wrap gap-1">
                          {account.roles?.length ? account.roles.map((role) => <Badge key={role.id}>{role.code}</Badge>) : <span className="text-sm text-slate-400">Tidak ada role</span>}
                        </div>
                      </td>
                      <td className="text-right"><IconButton label={`Pilih akun ${account.username}`} icon={selectedAccountId === account.akun_id ? <CheckCircle2 size={16} /> : <CircleOff size={16} />} onClick={() => selectAccount(account)} variant={selectedAccountId === account.akun_id ? "primary" : "ghost"} /></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </DataTableShell>
          </div>

          <div className="xl:col-span-4">
            <div className="macbook-card rounded-[1.5rem] p-5">
              <h2 className="text-xl font-black text-slate-950">Role untuk {selectedAccount?.username ?? "akun"}</h2>
              <p className="mt-1 text-sm text-slate-500">Centang role tambahan atau role khusus untuk akun yang dipilih.</p>
              <div className="mt-5 space-y-2">
                {roles.length === 0 ? <div className="rounded-2xl border border-dashed border-slate-300 p-5 text-center text-sm text-slate-400">Tidak ada data</div> : roles.map((role) => {
                  const active = accountRoleIds.includes(role.id);
                  return (
                    <label key={role.id} className="permission-checkbox-card cursor-pointer">
                      <input className="permission-checkbox" type="checkbox" checked={active} onChange={() => toggleAccountRole(role.id)} />
                      <span className="min-w-0"><b className="datatable-cell-wrap block text-slate-900">{role.name}</b><span className="break-words text-xs text-slate-500">{role.code}</span></span>
                    </label>
                  );
                })}
              </div>
            </div>
          </div>
        </section>
      ) : null}

      <section className="macbook-card rounded-[1.5rem] p-5">
        <div className="flex items-center gap-3">
          <div className="rounded-2xl bg-blue-600 p-3 text-white"><Layers3 size={20} /></div>
          <div>
            <h2 className="font-bold text-slate-950">Ringkasan modul permission</h2>
            <p className="text-sm text-slate-500">Permission tersedia dikelompokkan per modul agar audit akses lebih mudah.</p>
          </div>
        </div>
        <div className="mt-5 grid grid-cols-1 gap-3 md:grid-cols-3 xl:grid-cols-5">
          {(Object.entries(groupedPermissions) as [string, Permission[]][]).map(([module, items]) => (
            <div key={module} className="rounded-2xl border border-slate-200 bg-white/70 p-4">
              <div className="flex items-center justify-between gap-3">
                <span className="datatable-cell-wrap font-bold capitalize text-slate-800">{module}</span>
                <span className="rounded-full bg-slate-100 px-2 py-1 text-xs font-bold text-slate-500">{items.length}</span>
              </div>
            </div>
          ))}
        </div>
      </section>
    </main>
  );
}

function SummaryCard({ icon, label, value }: { icon: ReactNode; label: string; value: string }) {
  return (
    <div className="macbook-card rounded-[1.5rem] p-5">
      <div className="flex items-center gap-3">
        <div className="rounded-2xl bg-blue-600 p-3 text-white shadow-lg">{icon}</div>
        <div className="min-w-0">
          <p className="text-sm text-slate-500">{label}</p>
          <h2 className="truncate text-2xl font-black text-slate-950">{value}</h2>
        </div>
      </div>
    </div>
  );
}

function TabButton({ active, onClick, icon, label }: { active: boolean; onClick: () => void; icon: ReactNode; label: string }) {
  return (
    <button
      type="button"
      onClick={onClick}
      aria-label={label}
      title={label}
      className={`icon-button ${active ? "icon-button-primary" : "icon-button-ghost"}`}
    >
      {icon}
      <span className="sr-only">{label}</span>
      <span className="icon-button-tooltip" role="tooltip">{label}</span>
    </button>
  );
}

function Badge({ children }: { children: ReactNode }) {
  return <span className="inline-flex rounded-lg bg-slate-100 px-2 py-1 text-xs font-semibold text-slate-600">{children}</span>;
}

function Input({ label, value, onChange, placeholder }: { label: string; value: string; onChange: (value: string) => void; placeholder?: string }) {
  return (
    <label className="space-y-1 text-sm font-semibold text-slate-700">
      <span>{label}</span>
      <input className="premium-input px-3 py-2.5" value={value} onChange={(event) => onChange(event.target.value)} placeholder={placeholder} />
    </label>
  );
}

function getAccountInstansiLabel(account: AccountRoleSummary) {
  const extended = account as AccountRoleSummary & { nama_instansi?: string | null; instansi_label?: string | null; instansi_name?: string | null };
  return extended.instansi_label || extended.nama_instansi || extended.instansi_name || (account.instansi_id ? `Instansi #${account.instansi_id}` : "-");
}

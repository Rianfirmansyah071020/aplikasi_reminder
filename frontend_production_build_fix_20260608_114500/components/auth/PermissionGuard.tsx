"use client";

import { ReactNode, useEffect, useState } from "react";
import { AccessService } from "@/services/access.service";
import { getRole } from "@/lib/auth";

type Props = {
  permission?: string;
  fallback?: ReactNode;
  children: ReactNode;
};

export default function PermissionGuard({ permission, fallback = null, children }: Props) {
  const [allowed, setAllowed] = useState(!permission);

  useEffect(() => {
    if (!permission) {
      setAllowed(true);
      return;
    }
    if (getRole() === "super_admin") {
      setAllowed(true);
      return;
    }
    AccessService.me()
      .then((res) => {
        const permissions = res.permissions ?? [];
        setAllowed(permissions.includes(permission) || permissions.includes("*"));
      })
      .catch(() => setAllowed(false));
  }, [permission]);

  return allowed ? <>{children}</> : <>{fallback}</>;
}

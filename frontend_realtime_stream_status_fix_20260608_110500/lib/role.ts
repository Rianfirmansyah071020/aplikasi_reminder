import { getRole as getSessionRole, loadSession } from "./auth";

export type JwtPayload = {
  user_id: number;
  level: string;
  instansi_id: number;
  exp: number;
};

export const getUser = (): JwtPayload | null => {
  const level = getSessionRole();
  return level ? ({ level } as JwtPayload) : null;
};

export const getRole = (): string | null => {
  return getSessionRole();
};

export const isLoggedIn = async () => {
  const session = await loadSession();
  return !!session?.user;
};

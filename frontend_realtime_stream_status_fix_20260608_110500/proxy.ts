import { NextResponse } from "next/server";
import type { NextRequest } from "next/server";

export function proxy(request: NextRequest) {
  const token = request.cookies.get("token")?.value;
  const { pathname } = request.nextUrl;

  const isLoginPage = pathname === "/login";
  const isHomePage = pathname === "/";

  // =========================
  // 1. BELUM LOGIN
  // =========================
  if (!token) {
    // kalau akses dashboard → paksa login
    if (pathname.startsWith("/dashboard")) {
      return NextResponse.redirect(new URL("/login", request.url));
    }

    return NextResponse.next();
  }

  // =========================
  // 2. SUDAH LOGIN
  // =========================

  // kalau sudah login tapi masuk login page → redirect dashboard
  if (isLoginPage) {
    return NextResponse.redirect(new URL("/dashboard", request.url));
  }

  // optional: kalau akses home → arahkan ke dashboard
  if (isHomePage) {
    return NextResponse.redirect(new URL("/dashboard", request.url));
  }

  return NextResponse.next();
}

// route yang di-protect
export const config = {
  matcher: ["/", "/login", "/dashboard/:path*"],
};

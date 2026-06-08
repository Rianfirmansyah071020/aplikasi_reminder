"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import { faEye, faEyeSlash } from "@fortawesome/free-solid-svg-icons";
import { authService } from "@/services/auth.service";
import { setSession } from "@/lib/auth";
import Swal from "sweetalert2";
export default function LoginPage() {
  const router = useRouter();

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  const handleLogin = async () => {
    setError("");

    if (!username || !password) {
      setError("username dan password wajib diisi");
      Swal.fire({
        icon: "warning",
        title: "Gagal",
        text: "username dan password wajib diisi",
        timer: 1500,
        showConfirmButton: false,
      });
      return;
    }

    try {
      setLoading(true);

      const res = await authService.login(username, password);
      setSession(res.data);
      router.push("/dashboard");
    } catch (err) {
      const message = err instanceof Error ? err.message : "Username atau password salah";
      setError(message);
      Swal.fire({
        icon: "warning",
        title: "Gagal",
        text: message,
        timer: 2200,
        showConfirmButton: false,
      });
    } finally {
      setLoading(false);
    }
  };


  return (
    <main className="min-h-screen flex items-center justify-center bg-gradient-to-br from-blue-50 via-white to-purple-50 px-6">
      {/* CARD */}
      <div className="w-full max-w-md bg-white/80 backdrop-blur-xl border border-gray-100 shadow-2xl rounded-2xl p-8 space-y-6">
        {/* HEADER */}
        <div className="text-center space-y-2">
          <h1 className="text-3xl font-bold tracking-tight">Welcome Back</h1>
          <p className="text-gray-500 text-sm">
            Masuk ke sistem reminder message
          </p>
        </div>

        {/* ERROR */}
        {error && (
          <div className="bg-red-50 border border-red-200 text-red-600 text-sm px-4 py-2 rounded-xl">
            {error}
          </div>
        )}

        {/* FORM */}
        <div className="space-y-4">
          {/* username */}
          <div>
            <label className="text-sm text-gray-600">Username</label>
            <input
              suppressHydrationWarning
              type="text"
              name="username"
              autoComplete="username"
              className="w-full mt-1 px-4 py-3 rounded-xl border border-gray-200 text-black focus:outline-none focus:ring-2 focus:ring-blue-400"
              placeholder="username"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </div>

          {/* PASSWORD */}
          <div>
            <label className="text-sm text-gray-600">Password</label>

            <div className="relative mt-1">
              <input
                suppressHydrationWarning
                type={showPassword ? "text" : "password"}
                name="password"
                autoComplete="current-password"
                className="w-full px-4 py-3 rounded-xl border border-gray-200 text-black focus:outline-none focus:ring-2 focus:ring-blue-400"
                placeholder="••••••••"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />

              <button
                type="button"
                onClick={() => setShowPassword(!showPassword)}
                className="absolute right-3 top-3 text-sm text-gray-500 hover:text-gray-700"
              >
                <FontAwesomeIcon icon={showPassword ? faEyeSlash : faEye} />
              </button>
            </div>
          </div>

          {/* BUTTON */}
          <button
            onClick={handleLogin}
            disabled={loading}
            className={`
              w-full py-3 rounded-xl font-medium transition shadow-lg
              ${
                loading
                  ? "bg-gray-400 cursor-not-allowed"
                  : "bg-gradient-to-r from-blue-500 to-purple-500 hover:opacity-90 text-white"
              }
            `}
          >
            {loading ? "Logging in..." : "Login"}
          </button>
        </div>

        {/* FOOTER */}
        <p className="text-center text-sm text-gray-500 space-x-2">
          <span>Belum punya akun?</span>

          <span className="text-gray-300">|</span>

          <button
            type="button"
            className="text-blue-500 cursor-pointer hover:underline"
            onClick={() => router.push("/subscribe")}
          >
            Daftar Berlangganan
          </button>

          <span className="text-gray-300">|</span>

          <button
            type="button"
            className="text-blue-500 cursor-pointer hover:underline"
            onClick={() => router.push("/")}
          >
            Home
          </button>
        </p>
      </div>
    </main>
  );
}

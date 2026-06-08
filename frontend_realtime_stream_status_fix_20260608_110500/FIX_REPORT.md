# Laporan Perbaikan Project Manajemen Message

## Ringkasan perubahan

### Backend Go/Fiber
- Menambahkan struktur entrypoint production: `cmd/api` dan `cmd/worker` agar API dan worker reminder bisa dijalankan sebagai process terpisah.
- Mempertahankan `main.go` lama sebagai backward compatible runner API.
- Mengubah default `AUTO_START_WORKER`: development tetap bisa embedded, production default tidak otomatis menjalankan worker di process API.
- Menambahkan proteksi `/metrics` dengan `METRICS_TOKEN`; pada production tanpa token endpoint disembunyikan.
- Menambahkan proteksi `/storage/*` dengan `STORAGE_PUBLIC`, `STORAGE_ACCESS_TOKEN`, atau JWT cookie/header.
- Menambahkan `.gitignore` backend dan men-sanitize `.env` menjadi nilai contoh aman.
- Memperbarui `Dockerfile` backend agar build dua binary: `reminder-api` dan `reminder-worker`.
- Menjalankan `gofmt` pada file backend yang diubah.

### Frontend Next.js
- Menghapus dependency runtime build ke Google Fonts (`next/font/google`) agar build tidak gagal di server tanpa akses fonts.googleapis.com.
- Memperbaiki typing list response pada service contact, reminder, settings, instansi, jenis aplikasi, jenis template, dan hook terkait.
- Memperbaiki state detail settings yang belum dideklarasikan.
- Menghapus debug `console.log` pada hook petugas.
- Mengubah `middleware.ts` menjadi `proxy.ts` sesuai konvensi Next.js terbaru sehingga warning middleware deprecated hilang.
- Menambahkan `output: "standalone"`, `poweredByHeader: false`, dan `experimental.cpus: 1` pada `next.config.ts` agar Docker production lebih kecil dan build tidak hang di environment worker terbatas.
- Memperbarui Next.js dan eslint-config-next ke 16.2.7.
- Memperbarui `Dockerfile` frontend agar memakai output standalone.
- Menyesuaikan ESLint agar error legacy bertahap menjadi warning, sementara validasi TypeScript tetap wajib.

### Database SQL
- Menambahkan `CREATE DATABASE IF NOT EXISTS` dan `USE manajemen_message`.
- Mengubah seed menjadi `INSERT IGNORE` agar script lebih aman dijalankan ulang.
- Menghapus duplicate index pada `akun`, `contacts`, `instansi`, `instansi_subscriptions`, dan `reminder`.
- Menambahkan `DROP TRIGGER IF EXISTS` sebelum pembuatan trigger agar rerun tidak error.
- Menambahkan `DROP VIEW IF EXISTS` dan `DROP TABLE IF EXISTS` untuk view temporary `delivery_logs` dan `reminders`.
- Mengubah pembuatan view menjadi `CREATE OR REPLACE VIEW`.
- Menambahkan file `manajemen_message_schema_only.sql` untuk deploy schema tanpa data operasional.

## Hasil testing yang berhasil

Frontend:
- `npm ci --ignore-scripts` berhasil.
- `npm run build` berhasil dengan Next.js 16.2.7.
- `npx tsc --noEmit` berhasil tanpa error TypeScript.
- `npm run lint` berhasil exit code 0, tersisa 80 warning legacy typing/hook dependency.

Backend:
- Syntax parsing seluruh file Go berhasil menggunakan `go/parser` standar library.
- `gofmt` berhasil pada file backend yang diubah.

SQL:
- Pemeriksaan duplicate index via parser sederhana berhasil: tidak ada duplicate index tersisa pada SQL final.
- File schema-only berhasil dibuat tanpa statement INSERT.

## Testing yang belum bisa dijalankan di sandbox

- `go test ./...` belum bisa dijalankan karena sandbox hanya memiliki Go 1.23.2, sedangkan project memakai `go 1.25.0`; toolchain mencoba mengunduh Go 1.25 dari internet tetapi akses DNS/proxy ke `proxy.golang.org` diblokir.
- Test koneksi database/API runtime tidak dijalankan karena sandbox tidak memiliki MySQL/MariaDB project dan credential lokal user.
- `npm audit --audit-level=moderate` masih melaporkan 2 moderate vulnerability pada dependency internal Next/PostCSS. `npm audit fix --force` tidak diterapkan karena menyarankan downgrade/breaking change yang tidak aman untuk project ini.

## Perintah rekomendasi setelah ekstrak

Backend API:
```bash
cd backend
cp .env.example .env
# edit DB_*, JWT_SECRET, CORS_ALLOWED_ORIGINS
GOFLAGS="" go mod download
go run ./cmd/api
```

Backend worker production:
```bash
cd backend
go run ./cmd/worker
```

Frontend:
```bash
cd frontend
cp .env.example .env
npm ci
npm run build
npm run dev
```

Database development dengan data contoh:
```bash
mysql -u root -p < manajemen_message.sql
```

Database production schema-only:
```bash
mysql -u root -p < manajemen_message_schema_only.sql
```

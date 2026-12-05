# CORVEX Panel

Panel kontrol Minecraft dan Discord berbasis web. Frontend memakai React, TypeScript, Vite, Tailwind CSS, dan asset lokal.

> Status saat ini: frontend sudah bisa dijalankan dan dibuild. Dashboard masih memakai data demo sampai API Go selesai tersambung.

## Kebutuhan

- Node.js 18 atau lebih baru
- npm 9 atau lebih baru
- Go 1.22 atau lebih baru untuk backend
- `make` jika ingin memakai perintah Makefile

## Menjalankan frontend

Masuk ke folder frontend:

```bash
cd frontend
```

Install dependency:

```bash
npm ci
```

Jalankan development server:

```bash
npm run dev
```

Buka:

```text
http://localhost:5173
```

Vite meneruskan request berikut ke backend lokal:

```text
/api → http://localhost:8080
/ws  → ws://localhost:8080
```

Jika backend belum berjalan, halaman overview tetap tampil memakai data demo. Halaman API-dependent akan menampilkan status belum terhubung.

## Perintah frontend

Jalankan dari `frontend/`:

```bash
npm run dev        # Development server dengan HMR
npm run typecheck  # Cek TypeScript strict
npm run build      # Build production ke frontend/dist/
npm run preview    # Preview hasil production build
npm run lint       # Jalankan ESLint jika konfigurasi lint tersedia
```

Build yang sudah diverifikasi:

```text
npm run typecheck  PASS
npm run build      PASS
```

## Menjalankan backend Go

Dari root project:

```bash
go run ./cmd/corvex
```

Panel memakai default berikut:

```text
Host:     0.0.0.0
Port:     8080
Database: ./data/corvex.db
```

Override host dan port:

```bash
go run ./cmd/corvex --host 127.0.0.1 --port 8080
```

Gunakan config file:

```bash
go run ./cmd/corvex --config ./corvex.yaml
```

Perintah CLI yang tersedia di source:

```bash
corvex
corvex start
corvex status
corvex version
corvex update
corvex uninstall
corvex uninstall --purge
corvex migrate
```

Backend masih dalam tahap scaffold. Jika `go run ./cmd/corvex` gagal karena package backend yang belum selesai, jalankan frontend saja untuk melihat UI.

## Build frontend + binary

Jika backend sudah siap dan `make` tersedia:

```bash
make build
```

Perintah ini menjalankan:

1. `npm ci` di `frontend/`
2. `npm run build`
3. Build binary Go dengan output ke `bin/corvex`

Perintah lain:

```bash
make frontend-build  # Build frontend saja
make frontend-dev    # Jalankan Vite
make test            # Test package internal Go
make test-e2e        # Build lalu jalankan E2E test
make lint-frontend   # TypeScript + ESLint frontend
make clean           # Hapus hasil build
```

## Logo project

Logo sengaja tidak dibuat dengan teks atau CSS.

Tambahkan file logo di:

```text
frontend/public/brand/corvex-logo.svg
```

Setelah itu jalankan ulang:

```bash
cd frontend
npm run build
```

Aturan logo:

- gunakan file SVG/PNG milik project;
- jangan mengubah slot logo menjadi teks;
- jika file belum ada atau gagal dimuat, slot tetap kosong;
- UI tetap berjalan tanpa logo.

## Tampilan frontend

Route yang tersedia:

| URL | Fungsi |
| --- | --- |
| `/` | Overview server dan metrics demo |
| `/login` | Login admin |
| `/setup` | Setup password admin pertama |
| `/console` | Live console UI |
| `/discord` | Pengaturan Discord Bot |
| `/files` | File manager |
| `/instances` | Manajemen instance |
| `/tasks` | Scheduled tasks |
| `/users` | Sharing dan permission |
| `/ports` | Daftar port |
| `/backups` | Backup dan restore |
| `/settings` | Panel settings |

Style mengambil referensi dari:

```text
docs/reference/corvex_panel_design_system.md
docs/reference/corvex_panel_server_overview/code.html
docs/reference/corvex_panel_auth_first_time_setup/code.html
docs/reference/corvex_panel_discord_bridge/code.html
docs/reference/corvex_panel_file_manager/code.html
docs/reference/corvex_panel_plugins_mods/code.html
```

## Koneksi dan asset

Frontend tidak memakai CDN untuk icon, CSS, chart, atau logic aplikasi. Dependency dibundle oleh Vite ke `frontend/dist/`.

Jika browser kehilangan koneksi internet, banner berikut muncul:

```text
Tidak terhubung ke internet. Beberapa data live dan integrasi Discord mungkin tidak tersedia.
```

Font memakai fallback system sehingga kegagalan koneksi ke layanan font tidak menghentikan aplikasi. Jika module halaman gagal dimuat, error boundary menampilkan pesan dan tombol `Muat ulang`.

## Struktur penting

```text
CORVEX/
├── cmd/corvex/              # Entry point Go
├── docs/reference/          # PRD dan reference UI
├── frontend/
│   ├── public/brand/        # Tempat logo project
│   ├── src/components/      # Komponen UI
│   ├── src/hooks/           # Hook API dan koneksi
│   ├── src/pages/           # Halaman frontend
│   ├── src/types/           # Tipe domain/API
│   ├── dist/                # Hasil build Vite
│   └── package.json
├── internal/                # Package backend Go
├── docs/architecture/       # Flowchart dan struktur project
├── Makefile
└── go.mod
```

## Troubleshooting

### `npm ci` gagal

Pastikan versi Node dan npm cukup:

```bash
node --version
npm --version
```

Hapus dependency lokal lalu install ulang:

```bash
rm -rf node_modules
npm ci
```

PowerShell:

```powershell
Remove-Item -Recurse -Force node_modules
npm ci
```

### Port 5173 sudah dipakai

Jalankan Vite pada port lain:

```bash
npm run dev -- --port 5174
```

### API tidak terhubung

Pastikan backend berjalan di `http://localhost:8080`. Frontend tetap bisa dibuka dengan data demo, tetapi aksi server, login, file manager, Discord, dan WebSocket belum bekerja tanpa backend.

### Logo tidak tampil

Pastikan file berada tepat di:

```text
frontend/public/brand/corvex-logo.svg
```

Nama file dan folder memakai huruf kecil. Setelah menambah file, restart Vite atau jalankan build ulang.

## Dokumentasi

- PRD: `docs/reference/PRD CORVEX Panel.md`
- Design system: `docs/reference/corvex_panel_design_system.md`
- Flowchart: `docs/architecture/flowchart.mmd`
- Struktur project: `docs/architecture/structure.md`
- Frontend design: `docs/superpowers/specs/2026-12-03-corvex-frontend-design.md`

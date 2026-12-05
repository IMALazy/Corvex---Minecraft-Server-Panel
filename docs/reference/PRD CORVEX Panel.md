# PRD: CORVEX Panel

Versi 1.0 · Disusun oleh: Senior Product Manager & Principal Software Architect · Tanggal: 3 Desember 2026 · Status: Draft untuk Development

## 1. Ringkasan Eksekutif & Tujuan Produk

CORVEX Panel adalah panel kontrol manajemen server Minecraft berbasis web yang dirancang ringan, cepat, dan mudah dipasang. Panel didistribusikan sebagai satu file executable (single binary) untuk Windows dan Linux, sehingga pengguna tidak perlu menginstal runtime, database eksternal, atau dependensi tambahan. Keunggulan pembeda produk ini adalah integrasi mendalam dengan Discord: admin dapat mengontrol server, memantau status, dan menjembatani chat pemain langsung dari Discord.

Tujuan produk pada fase MVP:

- Menurunkan waktu instalasi dari rata-rata 30 menit menjadi kurang dari 5 menit untuk pengguna pemula.
- Menyediakan kontrol penuh server (start, stop, restart, konsol, file, backup) dalam satu dashboard.
- Menjadikan integrasi Discord sebagai alasan utama adopsi, dengan setup tanpa edit file manual.
- Menjaga keamanan akses melalui autentikasi yang kuat dan kontrol peran yang granular.

## 2. Target Pengguna & Persona

| Persona | Deskripsi | Kebutuhan Utama |
| --- | --- | --- |
| Pemilik Server (Owner) | Membangun dan membiayai server komunitas atau SMP, sering kali tanpa latar belakang sysadmin. | Instalasi cepat, status jelas, backup otomatis, kontrol penuh. |
| Admin Teknis | Mengelola plugin, konfigurasi, dan performa server. | Editor konfigurasi, konsol real-time, grafik resource, scheduler. |
| Moderator | Menjaga ketertiban server tanpa akses sensitif. | Konsol terbatas, restart server, lihat daftar pemain. |
| Pemain / Komunitas | Berinteraksi di Discord dan dalam game. | Chat bridge, status server, notifikasi. (Tidak mengakses panel.) |

## 3. Arsitektur Sistem & Alur Teknis

### 3.1 Stack Teknologi

- **Backend:** Golang. Dipilih karena sintaksnya sederhana, mudah di-maintain, mendukung cross-compile ke Windows (.exe) dan Linux dari satu sumber kode, serta efisien untuk mengelola proses server game dan koneksi WebSocket.
- **Frontend:** React, TypeScript, Vite, Tailwind CSS, dan shadcn/ui. Hasil build berupa aset statis yang di-embed ke dalam binary melalui `go:embed`.
- **Database:** SQLite (embedded) untuk konfigurasi panel, data server, jadwal tugas, dan kredensial admin.
- **Target OS:** Windows 10/11 dan Windows Server; Linux (Ubuntu, Debian, CentOS/RHEL, Arch). Arsitektur CPU: amd64 dan arm64.

### 3.2 Diagram Komponen

Binary CORVEX tunggal berisi tiga lapisan: (a) CLI dan entrypoint, (b) HTTP/WebSocket server beserta REST API dan aset frontend, dan (c) process manager yang menjalankan dan mengawasi proses Java/Bedrock server. Lapisan (b) dan (c) berkomunikasi melalui event bus internal. Modul integrasi Discord berjalan sebagai goroutine terpisah yang berlangganan event dari event bus.

### 3.3 Instalasi via curl

Instalasi Linux menggunakan `curl -fsSL <url>/install.sh | bash`. Skrip mendeteksi OS dan arsitektur CPU (amd64/arm64), mengunduh binary yang sesuai, memverifikasi checksum SHA-256, memberi izin eksekusi, dan menempatkannya di direktori PATH (misalnya `/usr/local/bin/corvex`). Di Windows, instalasi menggunakan PowerShell (`iwr <url>/install.ps1 | iex`) dengan perilaku setara, termasuk menambahkan direktori instalasi ke PATH pengguna.

Persyaratan keamanan instalasi: skrip wajib memverifikasi checksum, menggunakan HTTPS, dan tidak menjalankan perintah sudo tanpa pemberitahuan kepada pengguna.

### 3.4 Menjalankan Panel dan Tampilan Terminal

Admin menjalankan `corvex` atau `corvex start`. Saat panel aktif, terminal menampilkan ringkasan berikut:

- IP Address lokal dan publik
- Port aktif dan URL Web UI (misalnya `http://192.168.1.10:8080`)
- Status backend: `Status: Running`, versi aplikasi, uptime, dan status database (OK / error)

Ringkasan ini diperbarui setiap beberapa detik tanpa menghapus log penting. Flag yang didukung: `--port`, `--host`, `--config <path>`, `--no-banner`.

### 3.5 Alur Login Pertama Kali

Saat Web UI diakses dan belum ada password admin yang diinisialisasi, sistem menampilkan halaman setup. Pengguna wajib membuat password admin (minimal 12 karakter, dengan validasi kekuatan) sebelum dashboard dapat diakses. Endpoint setup nonaktif secara permanen setelah admin pertama dibuat.

### 3.6 Perintah Backend /resetpassword

Perintah `/resetpassword` tersedia di console interaktif backend. Aturan logikanya:

- **Kondisi A (belum pernah set atau reset password):** sistem langsung meminta password baru dan konfirmasinya, tanpa meminta password lama.
- **Kondisi B (sudah pernah set atau reset password):** sistem wajib meminta password sebelumnya untuk verifikasi. Jika cocok, barulah sistem meminta password baru dan konfirmasinya. Jika tidak cocok, reset ditolak dan dicatat di log audit.

Status Kondisi A atau B ditentukan dari field `password_set_at` dan `password_reset_count` pada tabel `admin_credentials`. Setelah reset sukses, seluruh sesi aktif dicabut.

### 3.7 Keamanan Autentikasi

- Hashing password menggunakan argon2id (parameter default: memory 64 MB, iterasi 3, parallelism 2) atau bcrypt dengan cost minimal 12.
- Sesi berbasis JWT dengan masa berlaku 12 jam, disimpan di cookie HttpOnly, Secure (jika HTTPS), dan SameSite=Strict.
- Rate-limiting pada endpoint login: maksimal 5 percobaan gagal per 15 menit per IP, dengan penguncian sementara 15 menit.
- Graceful shutdown: saat panel menerima SIGINT atau SIGTERM (atau Ctrl+C di Windows), panel mengirim perintah `stop` ke setiap server Minecraft yang berjalan, menunggu hingga 60 detik agar world tersimpan, lalu baru keluar. Jika timeout terlampaui, panel mencatat peringatan dan melanjutkan shutdown.

### 3.8 Alur WebSocket

Konsol live dan metrik real-time menggunakan WebSocket dengan autentikasi sesi yang sama. Satu koneksi dapat berlangganan ke beberapa channel (`console:<serverId>`, `metrics:<serverId>`, `status:<serverId>`). Server mengirim heartbeat setiap 20 detik; klien dianggap terputus jika tidak merespons dalam 60 detik.

### 3.9 Alur Discord Bot

Bot Discord berjalan di dalam proses CORVEX dan menggunakan token bot yang disimpan terenkripsi di SQLite. Bot membutuhkan intent `Guilds`, `GuildMessages`, dan `MessageContent`. Alur utama: (1) pesan dari channel bridge diteruskan ke konsol game sebagai perintah `tellraw` atau `say`; (2) event chat dari log server diteruskan ke channel Discord dengan nama dan avatar pemain; (3) slash command diverifikasi berdasarkan Discord Role sebelum dieksekusi; (4) embed status diperbarui melalui pesan yang di-edit, bukan pesan baru, untuk menghindari spam.

## 4. Spesifikasi Fitur Fungsional

### 4.1 Multi-Server Instance Management

**User Story:** Sebagai Admin Teknis, saya ingin membuat dan mengelola banyak instance server dari satu dashboard agar saya tidak perlu berpindah aplikasi.

**Acceptance Criteria:**

- Pengguna dapat membuat server baru dengan memilih tipe (Vanilla, Paper, Purpur, Spigot, Forge, Fabric) dan edisi (Java atau Bedrock).
- Setiap server memiliki direktori terisolasi, port unik, dan konfigurasi memori (Xms/Xmx) yang dapat diubah.
- Sistem menolak pembuatan server jika port sudah dipakai, dengan pesan kesalahan yang jelas.
- Daftar server menampilkan status, port, versi, dan penggunaan RAM terkini.

**Edge Cases:** Port bentrok dengan layanan OS; direktori server dihapus manual di disk saat panel berjalan (panel harus mendeteksi dan menandai server sebagai "missing files"); Java tidak terpasang atau versi tidak kompatibel (panel menampilkan panduan dan mencegah start).

### 4.2 Power Control & Live Console

**User Story:** Sebagai Moderator, saya ingin menyalakan, mematikan, dan me-restart server dan melihat log secara langsung.

**Acceptance Criteria:**

- Tombol Start, Stop, Restart, dan Force Kill tersedia dengan konfirmasi untuk aksi destruktif.
- Stop normal mengirim perintah `stop` ke server Minecraft; Force Kill mengirim sinyal kill setelah konfirmasi ganda.
- Konsol menampilkan log real-time, mendukung scrollback (minimal 5.000 baris terakhir di memori, riwayat lengkap tersimpan di file log), filter pencarian (teks dan level log), dan input perintah.
- Setiap perintah yang dikirim dari panel dicatat beserta nama pengguna pelaku.

**Edge Cases:** Server crash saat start (status menjadi Crashed, log terakhir ditampilkan); perintah dikirim saat server Offline (ditolak dengan pesan); koneksi WebSocket terputus (klien melakukan reconnect otomatis dengan backoff eksponensial).

### 4.3 Resource & Game Monitoring

**User Story:** Sebagai Admin Teknis, saya ingin melihat penggunaan CPU, RAM, disk, dan network agar saya tahu kapan perlu upgrade.

**Acceptance Criteria:**

- Grafik CPU, RAM, Disk I/O, dan Network diperbarui setiap 2 detik untuk sesi aktif, dengan retensi data 24 jam.
- Indikator status Minecraft menampilkan Online/Offline, jumlah pemain aktif, daftar pemain, dan TPS (jika tersedia dari plugin atau API Paper/Purpur).
- Data TPS diambil melalui perintah `tps` atau integrasi plugin ringan; jika tidak tersedia, kolom ditampilkan sebagai "N/A".

**Edge Cases:** Server tidak mendukung TPS (Vanilla); pemantauan proses yang dijalankan di container tanpa akses metrik sistem penuh.

### 4.4 Web File Manager

**User Story:** Sebagai Admin Teknis, saya ingin mengelola file server langsung dari browser.

**Acceptance Criteria:**

- Eksplorasi direktori dengan breadcrumb, sorting, dan pencarian nama file.
- Upload dan download file, termasuk upload multi-file dengan progres.
- Kompresi dan ekstraksi ZIP.
- Editor teks bawaan dengan syntax highlighting untuk `server.properties`, `bukkit.yml`, `spigot.yml`, `paper.yml`, `.json`, dan `.yml`. Editor memvalidasi format JSON dan YAML sebelum menyimpan.
- Sebelum menyimpan file konfigurasi saat server berjalan, panel menampilkan peringatan bahwa perubahan memerlukan restart.

**Edge Cases:** Path traversal (semua path wajib di-resolve dan divalidasi berada di dalam direktori server); file berukuran besar (upload maksimal dikonfigurasi, default 2 GB); file terkunci oleh proses lain di Windows.

### 4.5 One-Click Core & Plugin/Mod Installer

**User Story:** Sebagai Owner, saya ingin memasang atau memperbarui core server dan plugin tanpa mencari file secara manual.

**Acceptance Criteria:**

- Pemilihan versi core (PaperMC, Purpur, Vanilla) dari API resmi masing-masing, dengan indikator versi terbaru.
- Unduhan core diverifikasi dengan checksum yang disediakan penyedia.
- Pencarian plugin dan mod melalui API Modrinth, dengan filter versi Minecraft dan loader.
- Sebelum install, panel memeriksa kompatibilitas dengan versi core dan menampilkan peringatan jika tidak cocok.
- Pembaruan core menyimpan backup otomatis dari versi sebelumnya.

**Edge Cases:** API eksternal tidak tersedia (fallback ke cache lokal atau pesan error); dependensi plugin tidak terpenuhi; plugin yang sama sudah terpasang dengan versi berbeda.

### 4.6 Automated Task Scheduler

**User Story:** Sebagai Owner, saya ingin menjadwalkan restart berkala, backup, dan pengumuman otomatis.

**Acceptance Criteria:**

- Jadwal berbasis cron expression (5 field) atau interval sederhana (misalnya setiap 6 jam).
- Tipe tugas: restart server, backup server, dan kirim perintah konsol (misalnya `say Server restart dalam 5 menit`).
- Tugas dapat diaktifkan, dinonaktifkan, dan memiliki riwayat eksekusi (berhasil, gagal, waktu).
- Restart terjadwal mengirim peringatan in-game beberapa menit sebelumnya sesuai konfigurasi.

**Edge Cases:** Tugas bertabrakan dengan backup yang sedang berjalan (tugas ditunda atau dilewati dengan log); zona waktu server berbeda dengan zona waktu panel (gunakan zona waktu yang dikonfigurasi di panel, default zona sistem).

### 4.7 Backup & Restore System

**User Story:** Sebagai Owner, saya ingin backup otomatis dan dapat memulihkan server dengan satu klik.

**Acceptance Criteria:**

- Backup dibuat dalam format arsip terkompresi (ZIP atau tar.gz) untuk seluruh direktori server atau folder world tertentu.
- Retensi otomatis: menyimpan N backup terakhir (dikonfigurasi per server).
- Restore satu klik: sebelum restore, server dihentikan, backup kondisi saat ini dibuat otomatis, lalu data dipulihkan.
- Notifikasi keberhasilan atau kegagalan backup.

**Edge Cases:** Disk penuh saat backup (proses dibatalkan dan file parsial dihapus); backup dilakukan saat world sedang ditulis (panel menjalankan `save-off` dan `save-all` sebelum arsip, lalu `save-on` setelahnya untuk server Minecraft yang mendukungnya).

### 4.8 User & Role-Based Access Control (RBAC)

**User Story:** Sebagai Owner, saya ingin memberikan akses terbatas kepada moderator tanpa membuka pengaturan sensitif.

**Peran Default:**

| Izin | Owner | Admin | Moderator |
| --- | --- | --- | --- |
| Lihat dashboard dan status | Ya | Ya | Ya |
| Konsol (lihat dan kirim perintah) | Ya | Ya | Terbatas (perintah whitelist) |
| Start, Stop, Restart | Ya | Ya | Ya |
| Force Kill | Ya | Ya | Tidak |
| File Manager | Ya | Ya | Tidak |
| Pengaturan panel dan integrasi Discord | Ya | Terbatas | Tidak |
| Manajemen pengguna | Ya | Tidak | Tidak |
| Backup dan restore | Ya | Ya | Tidak |

Izin bersifat granular dan dapat dikustomisasi per server. Setiap perubahan izin dicatat di log audit.

**Acceptance Criteria:** Akses ke endpoint yang tidak diizinkan mengembalikan HTTP 403 dan tidak mengungkap keberadaan resource. Owner tidak dapat dihapus atau diturunkan perannya oleh pengguna lain, kecuali melalui `/resetpassword` di console backend.

## 5. Fitur Eksklusif: Integrasi Mendalam dengan Discord

### 5.1 Setup Mudah di Web UI

Tab Integrasi di dashboard memuat formulir untuk Bot Token, Guild (Server) ID, Channel ID (chat bridge, status, dan log admin), dan Webhook URL. Tombol "Test Connection" memverifikasi token dan izin bot sebelum disimpan. Token ditampilkan dalam bentuk tersamar setelah disimpan.

### 5.2 Two-Way Live Chat Bridge

Pesan dari Discord diteruskan ke game dengan format `[Discord] NamaPengguna: pesan`. Pesan dari game diteruskan ke Discord melalui webhook dengan nama dan avatar pemain (diambil dari layanan avatar publik berbasis UUID untuk Java dan XUID untuk Bedrock). Pesan dari bot sendiri diabaikan untuk mencegah loop. Filter kata terlarang dapat diaktifkan.

### 5.3 Live Server Status Embed

Embed diperbarui setiap 60 detik (dapat dikonfigurasi, minimum 30 detik untuk menghindari rate limit) dan menampilkan status Online/Offline, IP dan port server, versi Minecraft, jumlah dan daftar pemain online, dan TPS. Jika server offline, embed menunjukkan status Offline dengan warna merah.

### 5.4 Remote Control via Slash Commands

Perintah yang didukung: `/start`, `/stop`, `/restart`, `/status`, dan `/cmd <perintah_server>`. Hanya anggota dengan Discord Role yang dikonfigurasi di panel (misalnya Role "CORVEX Admin") yang dapat mengeksekusi perintah. Perintah `/cmd` memiliki daftar whitelist yang dapat dikonfigurasi dan secara default memblokir perintah berisiko seperti `op`, `deop`, dan `stop` tanpa konfirmasi. Setiap eksekusi dicatat dengan ID Discord pelaku.

### 5.5 Notifikasi Event & Alert Otomatis

Event yang dikirim ke channel log admin: server menyala, mati, crash, pemain bergabung dan keluar (opsional, dapat dimatikan), backup selesai, dan backup gagal. Setiap jenis notifikasi dapat diaktifkan atau dinonaktifkan secara terpisah. Notifikasi crash dikirim dengan cuplikan log terakhir.

## 6. Spesifikasi Non-Fungsional

| Kategori | Target |
| --- | --- |
| Ukuran binary | Di bawah 60 MB per platform termasuk aset frontend |
| Waktu start panel | Di bawah 2 detik pada perangkat dengan 2 vCPU dan 2 GB RAM |
| Memori panel saat idle | Di bawah 80 MB tanpa server berjalan |
| Latensi API (p95) | Di bawah 150 ms untuk endpoint baca; di bawah 300 ms untuk aksi kontrol |
| Latensi konsol | Di bawah 500 ms dari output server ke tampilan browser |
| Konkurensi | Mendukung minimal 20 server Minecraft dan 50 sesi WebSocket aktif pada satu node |
| Ketersediaan | Panel dapat dipulihkan otomatis oleh service manager (systemd atau Windows Service) |
| Keamanan | Password di-hash, sesi HttpOnly, rate-limiting, validasi path, CSRF protection untuk aksi state-changing, dan HTTPS opsional via reverse proxy |
| Privasi | Token Discord dan kredensial terenkripsi at rest menggunakan kunci yang diturunkan dari file kunci lokal dengan izin terbatas |
| Kompatibilitas | Windows 10/11, Windows Server 2019 ke atas, Ubuntu 22.04 ke atas, Debian 11 ke atas, CentOS/RHEL 8 ke atas, Arch Linux (rolling) |
| Aksesibilitas | Web UI responsif untuk desktop dan tablet; dukungan mobile dasar untuk monitoring dan kontrol |
| Logging | Log aplikasi terstruktur (JSON) dengan rotasi harian dan retensi 14 hari |

## 7. Rancangan Skema Database (SQLite) & Struktur API/CLI

### 7.1 Skema Tabel

- **admin\_credentials:** `id`, `username`, `password_hash`, `password_set_at`, `password_reset_count`, `created_at`, `updated_at`.
- **users:** `id`, `username`, `password_hash`, `role` (owner, admin, moderator, custom), `is_active`, `created_at`.
- **user\_permissions:** `id`, `user_id`, `server_id` (nullable untuk izin global), `permission_key`, `granted`.
- **sessions:** `id`, `user_id`, `token_hash`, `expires_at`, `ip_address`, `user_agent`, `revoked_at`.
- **servers:** `id`, `name`, `edition` (java, bedrock), `core_type`, `version`, `directory_path`, `port`, `memory_min_mb`, `memory_max_mb`, `auto_start`, `created_at`.
- **server\_states:** `server_id`, `status` (offline, starting, running, stopping, crashed), `pid`, `started_at`, `last_heartbeat_at`.
- **metrics\_samples:** `id`, `server_id`, `cpu_percent`, `ram_mb`, `disk_io_bytes`, `net_rx_bytes`, `net_tx_bytes`, `tps`, `player_count`, `sampled_at`. Data lebih dari 24 jam dihapus otomatis.
- **console\_logs:** `id`, `server_id`, `level`, `message`, `created_at`. Retensi dapat dikonfigurasi.
- **scheduled\_tasks:** `id`, `server_id`, `name`, `task_type`, `cron_expression`, `interval_seconds`, `payload_json`, `is_enabled`, `next_run_at`.
- **task\_runs:** `id`, `task_id`, `status`, `started_at`, `finished_at`, `error_message`.
- **backups:** `id`, `server_id`, `file_path`, `size_bytes`, `status`, `created_at`, `triggered_by`.
- **backup\_policies:** `server_id`, `retention_count`, `schedule_id`.
- **discord\_config:** `id`, `bot_token_encrypted`, `guild_id`, `chat_channel_id`, `status_channel_id`, `log_channel_id`, `webhook_url_encrypted`, `admin_role_id`, `updated_at`.
- **discord\_events:** `id`, `event_type`, `payload_json`, `created_at`.
- **audit\_logs:** `id`, `actor_type` (user, discord, system), `actor_id`, `action`, `target`, `metadata_json`, `ip_address`, `created_at`.

### 7.2 Struktur REST API (Ringkasan)

| Method | Endpoint | Fungsi |
| --- | --- | --- |
| POST | /api/setup | Membuat admin pertama (hanya saat belum ada admin) |
| POST | /api/auth/login | Login dan penerbitan sesi |
| POST | /api/auth/logout | Mencabut sesi |
| GET | /api/servers | Daftar server |
| POST | /api/servers | Membuat server baru |
| POST | /api/servers/:id/start | Start server |
| POST | /api/servers/:id/stop | Stop server |
| POST | /api/servers/:id/restart | Restart server |
| POST | /api/servers/:id/kill | Force kill (memerlukan konfirmasi) |
| GET | /api/servers/:id/metrics | Data metrik historis |
| GET | /api/servers/:id/files | Daftar file (query: path) |
| PUT | /api/servers/:id/files | Menulis file |
| POST | /api/servers/:id/backups | Membuat backup |
| POST | /api/servers/:id/backups/:bid/restore | Restore backup |
| GET/POST/PUT/DELETE | /api/servers/:id/tasks | Kelola scheduler |
| GET/PUT | /api/integrations/discord | Konfigurasi Discord |
| POST | /api/integrations/discord/test | Uji koneksi bot |
| GET | /api/users | Manajemen user (Owner) |
| WS | /ws | Konsol, metrik, dan status real-time |

Semua endpoint selain `/api/setup` dan `/api/auth/login` memerlukan sesi valid. Respons error menggunakan format JSON dengan kode dan pesan yang konsisten.

### 7.3 Struktur CLI Commands

| Perintah | Fungsi |
| --- | --- |
| `corvex` atau `corvex start` | Menjalankan panel dan menampilkan ringkasan terminal |
| `corvex --port <n> --host <ip>` | Override port dan host |
| `corvex --config <path>` | Menggunakan file konfigurasi kustom |
| `corvex version` | Menampilkan versi |
| `corvex status` | Menampilkan status panel yang berjalan |
| `corvex update` | Memeriksa dan memasang versi terbaru |
| `corvex uninstall` | Menghapus binary dan PATH (data dipertahankan kecuali dengan flag `--purge`) |

Perintah interaktif di console backend: `/resetpassword`, `/users`, `/help`, `/exit`.

## 8. Roadmap Pengembangan

### Fase 1: MVP (Target 12 minggu)

- Instalasi via curl (Linux dan Windows), CLI start, dan ringkasan terminal.
- Setup admin pertama, login, dan `/resetpassword` dengan kedua kondisi.
- Multi-server untuk Vanilla, Paper, dan Purpur (Java).
- Power control dan live console.
- Monitoring CPU, RAM, dan status server dasar.
- File manager dasar dengan editor konfigurasi.
- Backup manual dan otomatis dengan retensi.
- RBAC dengan peran Owner, Admin, dan Moderator.
- Discord: setup, status embed, dan slash command dasar (`/start`, `/stop`, `/restart`, `/status`).

### Fase 2: Lanjutan (Target 8 minggu setelah MVP)

- Chat bridge dua arah dan notifikasi event lengkap.
- Installer plugin dan mod melalui Modrinth.
- Dukungan Forge, Fabric, dan Spigot.
- Dukungan Bedrock.
- Scheduler lanjutan dengan peringatan in-game dan riwayat eksekusi.
- Grafik TPS dan integrasi metrik plugin.

### Fase 3: Ekspansi

- Multi-node (satu panel mengelola beberapa mesin).
- Plugin/extension API untuk pengembang pihak ketiga.
- Mode HTTPS otomatis dan integrasi reverse proxy.
- Aplikasi mobile pendamping.

## 9. Metrik Keberhasilan (KPIs)

| Metrik | Target MVP | Cara Ukur |
| --- | --- | --- |
| Waktu instalasi rata-rata | Di bawah 5 menit | Telemetri opsional saat install (opt-in) |
| Tingkat keberhasilan instalasi | Di atas 95% | Log instalasi dan laporan error |
| Waktu ke dashboard pertama kali | Di bawah 3 menit setelah instalasi | Analitik event onboarding |
| Retensi mingguan admin | Di atas 40% | Sesi aktif per minggu |
| Adopsi integrasi Discord | Di atas 50% dari instalasi aktif | Jumlah konfigurasi Discord tersimpan |
| Insiden kehilangan data world | Nol | Laporan insiden |
| Waktu respons konsol (p95) | Di bawah 500 ms | Pengukuran di staging |
| Tingkat crash panel | Di bawah 0,1% sesi | Log crash |

## 10. Risiko dan Mitigasi

- **Perubahan API pihak ketiga (Modrinth, Discord):** abstraksi adapter dan pengujian kontrak berkala.
- **Perbedaan perilaku Windows dan Linux pada manajemen proses:** lapisan abstraksi process manager dengan pengujian di kedua platform sejak sprint pertama.
- **Kebocoran token Discord:** enkripsi at rest, redaksi di log, dan rotasi token yang mudah.
- **Kehilangan data world saat restart paksa:** graceful shutdown wajib, backup otomatis sebelum restore, dan Force Kill dengan konfirmasi ganda.

## 11. Pertanyaan Terbuka

- Apakah telemetri instalasi akan diaktifkan secara default atau hanya opt-in?
- Apakah lisensi produk akan bersifat open source atau komersial?\
jawaban : Opensource dan tele diaktifkan

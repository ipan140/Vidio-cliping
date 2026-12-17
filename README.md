# Clipper Backend (Modular Monolith)

Backend aplikasi kliping video & pencarian track kliping otomatis berbasis **Go + Echo v4 + GORM + PostgreSQL (Multi-Schema) + Redis + RabbitMQ**.

## Fitur Utama
- **Modular Monolith** (`cmd/server` + `app/modules/`): `auth`, `core` (+ Multi-Provider AI Gateway), `sources`, `tracks`, `clips`, `reviews`, `jobs`.
- **PostgreSQL Multi-Schema**: Isolasi tabel pada schema `auth`, `core`, `sources`, `tracks`, `clips`, `reviews`, dan `jobs`.
- **Dua mode antrean** (dipilih otomatis saat start):
  - `rabbitmq` — bila broker tersambung: worker mengonsumsi queue seperti biasa.
  - `database` — bila RabbitMQ gagal konek: job disimpan ke tabel `jobs.jobs` dan diproses
    in-process oleh `jobs.Worker` (polling 2 detik, retry dengan backoff, `FOR UPDATE SKIP LOCKED`).
  Mode aktif terlihat di `GET /health` (`queue_mode`) beserta `pending_jobs`.
- **Pipeline asinkron** (berjalan di kedua mode):
  - `ingest`: Unduh video & subtitle via `yt-dlp`.
  - `track_finder`: Deteksi & ranking kandidat klip (AI + fallback deterministik).
  - `clip_render`: Potong segmen 9:16 (`1080x1920`) via `ffmpeg` dengan pembatasan concurrency.
  - `audit`: Pencatatan audit log asinkron.
- **Real-time Progress**: WebSocket Hub (`/ws`) untuk status progres ke frontend.

## Menjalankan Proyek
```bash
cp .env.example .env
make run
```

Atau jalankan terpisah antara HTTP server dan worker:
```bash
make server
make worker
```

## Kebutuhan binary eksternal
`ffmpeg` dan `yt-dlp` harus tersedia di `PATH`, atau arahkan lewat `.env`:
```
FFMPEG_BIN=C:\tools\ffmpeg.exe
YTDLP_BIN=C:\tools\yt-dlp.exe
```
`GET /health` melaporkan `ffmpeg_available` / `ytdlp_available` sehingga dasbor bisa
memperingatkan sebelum job dijalankan.

### Uji pipeline tanpa binary asli
Folder `.stubs/` berisi dua program Go kecil yang meniru `ffmpeg`/`yt-dlp`
(menyalin berkas, bukan melakukan encoding). Berguna untuk menguji alur
`queued → transcribed → tracks → ready` di mesin tanpa akses internet:

```powershell
$env:FFMPEG_BIN="D:\Short vidio clipper\.stubs\bin\ffmpeg.exe"
$env:YTDLP_BIN="D:\Short vidio clipper\.stubs\bin\yt-dlp.exe"
go run ./cmd/server
```
Hasil klip dari stub hanyalah salinan berkas — bukan video yang benar-benar dipotong.

# Clipper Backend (Modular Monolith)

Backend aplikasi kliping video & pencarian track kliping otomatis berbasis **Go + Echo v4 + GORM + PostgreSQL (Multi-Schema) + Redis + RabbitMQ**.

## Fitur Utama
- **Modular Monolith** (`cmd/server` + `app/modules/`): `auth`, `core` (+ Multi-Provider AI Gateway), `sources`, `tracks`, `clips`, `reviews`.
- **PostgreSQL Multi-Schema**: Isolasi tabel pada schema `auth`, `core`, `sources`, `tracks`, `clips`, dan `reviews`.
- **Event-Driven Workers (RabbitMQ)**:
  - `StartIngestWorker`: Unduh video & subtitle via `yt-dlp`.
  - `StartTrackFinderWorker`: Deteksi & ranking kandidat track kliping (AI + fallback deterministik).
  - `StartClipRenderWorker`: Potong segmen 9:16 (`1080x1920`) via `ffmpeg` dengan pembatasan concurrency.
  - `StartAuditWorker`: Pencatatan audit log asinkron.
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

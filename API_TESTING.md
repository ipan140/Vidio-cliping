# API Testing Guide (`clipper-backend`)

Base URL: `http://localhost:8080/api/v1`

## 1. Health Check
```bash
curl http://localhost:8080/health
```

## 2. Register & Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","full_name":"Creator"}'

curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```
Simpan `token` dari respons login sebagai `<TOKEN>`.

## 3. Create Workspace
```bash
curl -X POST http://localhost:8080/api/v1/workspaces \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"name":"My Content Workspace"}'
```
Simpan `id` workspace sebagai `<WORKSPACE_ID>`.

## 4. Ingest Video (YouTube URL atau Upload Lokal)
**Via URL:**
```bash
curl -X POST http://localhost:8080/api/v1/sources/ingest \
  -H "Authorization: Bearer <TOKEN>" \
  -H "X-Workspace-ID: <WORKSPACE_ID>" \
  -H "Content-Type: application/json" \
  -d '{"url":"https://www.youtube.com/watch?v=dQw4w9WgXcQ"}'
```
**Via Upload Lokal:**
```bash
curl -X POST http://localhost:8080/api/v1/sources/upload \
  -H "Authorization: Bearer <TOKEN>" \
  -H "X-Workspace-ID: <WORKSPACE_ID>" \
  -F "file=@/path/to/video.mp4"
```

## 5. List Candidate Tracks & Render Clip
```bash
curl http://localhost:8080/api/v1/tracks/source/<SOURCE_ID> \
  -H "Authorization: Bearer <TOKEN>" \
  -H "X-Workspace-ID: <WORKSPACE_ID>"

curl -X POST http://localhost:8080/api/v1/clips/render \
  -H "Authorization: Bearer <TOKEN>" \
  -H "X-Workspace-ID: <WORKSPACE_ID>" \
  -H "Content-Type: application/json" \
  -d '{"source_id":"<SOURCE_ID>","track_id":"<TRACK_ID>","hook":"Watch this!"}'
```

## 6. Download Video & `.srt`, lalu Submit Review
```bash
curl -O http://localhost:8080/api/v1/clips/<CLIP_ID>/video -H "Authorization: Bearer <TOKEN>" -H "X-Workspace-ID: <WORKSPACE_ID>"
curl -O http://localhost:8080/api/v1/clips/<CLIP_ID>/srt -H "Authorization: Bearer <TOKEN>" -H "X-Workspace-ID: <WORKSPACE_ID>"

curl -X POST http://localhost:8080/api/v1/reviews \
  -H "Authorization: Bearer <TOKEN>" \
  -H "X-Workspace-ID: <WORKSPACE_ID>" \
  -H "Content-Type: application/json" \
  -d '{"clip_id":"<CLIP_ID>","decision":"approve","feedback":"Great pacing!"}'
```

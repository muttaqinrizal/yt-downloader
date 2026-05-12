# YT Downloader

A fast, private YouTube video downloader built with **Go** and **yt-dlp**. Features a premium dark glassmorphism UI with real-time download progress.

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go&logoColor=white)
![yt-dlp](https://img.shields.io/badge/yt--dlp-2026.3.17+-FF0000?style=flat&logo=youtube&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-green?style=flat)

---

## ✨ Features

- 🎥 Paste any YouTube URL and instantly preview video info (thumbnail, title, duration, channel)
- 📐 Choose download format: **1080p / 720p / 480p / 360p** or **MP3 audio**
- ⚡ Real-time download progress via **Server-Sent Events (SSE)**
- 📋 Download history panel with live status indicators
- 💾 Direct browser save after completion
- 🌑 Stunning dark glassmorphism UI with animated gradient accents

---

## 🛠 Tech Stack

| Layer      | Technology           |
|------------|----------------------|
| Backend    | Go (stdlib only)     |
| Downloader | yt-dlp               |
| Frontend   | HTML + CSS + JS      |
| Streaming  | Server-Sent Events   |

---

## 📋 Requirements

### Local Setup
- **Go 1.22+**
- **FFmpeg** — Required for merging video and audio formats.
- **yt-dlp (latest)** — YouTube frequently breaks older versions. Always install the latest:

  ```bash
  # Recommended (pip)
  pip install -U yt-dlp

  # On Debian/Ubuntu with PEP 668
  pip install -U yt-dlp --break-system-packages
  ```

### Docker Setup (Recommended)
- **Docker** and **Docker Compose**
- *No need to install Go, FFmpeg, or yt-dlp manually!*

---

## 🚀 Getting Started

### Option 1: Docker (Fastest)
The easiest way to run the application with all dependencies pre-configured.

```bash
# Start the container
docker compose up -d

# Open in browser
# Note: Docker defaults to port 8081 to avoid local conflicts
xdg-open http://localhost:8081
```

### Option 2: Local Setup
```bash
# Start the server
go run main.go

# Open in browser
xdg-open http://localhost:8080
```

Downloaded files are saved to the `./downloads/` directory.

---

## 📁 Project Structure

```
yt-downloader/
├── main.go              # HTTP server entry point, route registration
├── go.mod               # Go module (stdlib only, no external deps)
├── store/
│   └── store.go         # Thread-safe in-memory job store + SSE channels
├── handler/
│   ├── info.go          # GET /api/info   — fetch video metadata via yt-dlp
│   ├── download.go      # POST /api/download, GET /api/file, GET /api/history
│   └── sse.go           # GET /api/progress — real-time SSE stream
└── static/
    ├── index.html       # Single-page UI
    ├── style.css        # Dark glassmorphism design system
    └── app.js           # Frontend logic (fetch info, SSE, history)
```

---

## 🔌 API Reference

| Method | Endpoint        | Params / Body                  | Description                        |
|--------|-----------------|--------------------------------|------------------------------------|
| `GET`  | `/api/info`     | `?url=<youtube_url>`           | Fetch video metadata (JSON)        |
| `POST` | `/api/download` | `{url, format, title}` (JSON)  | Start a download job → `{id}`      |
| `GET`  | `/api/progress` | `?id=<job_id>`                 | SSE stream of progress events      |
| `GET`  | `/api/history`  | —                              | List all download jobs (JSON)      |
| `GET`  | `/api/file`     | `?id=<job_id>`                 | Serve completed file for download  |

### Supported Formats

| Format | Description                          |
|--------|--------------------------------------|
| `1080p`| Full HD MP4 (video + audio merged)   |
| `720p` | HD MP4                               |
| `480p` | SD MP4                               |
| `360p` | Low SD MP4                           |
| `mp3`  | Audio only, extracted as MP3         |

---

## 🔧 Troubleshooting

| Error | Cause | Fix |
|-------|-------|-----|
| "Failed to fetch video info" | yt-dlp is outdated | `pip install -U yt-dlp` (Local) or `docker compose build --no-cache` (Docker) |
| Port already in use | Previous server still running | `kill $(lsof -ti:8080)` or check Docker containers |
| Docker build fails | Missing context | Run `docker compose build` from project root |
| Permission denied | Downloads volume issue | Ensure `downloads/` directory is writable |

---

## 📜 License

MIT — feel free to use, modify, and distribute.

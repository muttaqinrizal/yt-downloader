package main

import (
	"log"
	"net/http"
	"os/exec"

	"yt-downloader/handler"
)

func main() {
	// Pre-flight check for yt-dlp
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		log.Fatal("❌ yt-dlp not found in PATH. Install it with: pip install yt-dlp")
	}
	log.Println("✅ yt-dlp found")

	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/info", handler.Info)
	mux.HandleFunc("/api/download", handler.Download)
	mux.HandleFunc("/api/progress", handler.Progress)
	mux.HandleFunc("/api/history", handler.History)
	mux.HandleFunc("/api/file", handler.File)

	// Serve static frontend
	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/", fs)

	addr := ":8080"
	log.Printf("🚀 YouTube Downloader running at http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

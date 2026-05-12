package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"os/exec"
)

// Info handles GET /api/info?url=... and returns video metadata via yt-dlp --dump-json.
func Info(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	url := r.URL.Query().Get("url")
	if url == "" {
		jsonError(w, "url parameter is required", http.StatusBadRequest)
		return
	}

	cmd := exec.Command("yt-dlp", "--dump-json", "--no-playlist", url)
	out, err := cmd.Output()
	if err != nil {
		log.Printf("[info] yt-dlp error for %s: %v", url, err)
		jsonError(w, "Failed to fetch video info. Please check the URL and try again.", http.StatusBadRequest)
		return
	}

	var raw map[string]interface{}
	if err := json.Unmarshal(out, &raw); err != nil {
		jsonError(w, "Failed to parse video info", http.StatusInternalServerError)
		return
	}

	info := map[string]interface{}{
		"title":       getString(raw, "title"),
		"thumbnail":   getString(raw, "thumbnail"),
		"duration":    getFloat(raw, "duration"),
		"uploader":    getString(raw, "uploader"),
		"view_count":  getFloat(raw, "view_count"),
		"webpage_url": getString(raw, "webpage_url"),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

// -------- helpers --------

func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func getFloat(m map[string]interface{}, key string) float64 {
	if v, ok := m[key]; ok {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return 0
}

package handler

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"yt-downloader/store"
)

// downloadsDir is where all downloaded files are stored.
const downloadsDir = "./downloads"

var (
	progressRe = regexp.MustCompile(`\[download\]\s+(\d+\.?\d*)%`)
	speedRe    = regexp.MustCompile(`at\s+([^\s]+)`)
	etaRe      = regexp.MustCompile(`ETA\s+([^\s]+)`)
	destRe     = regexp.MustCompile(`(?:Destination:|Merging formats into) "?([^"]+)"?`)
)

// Download handles POST /api/download.
// Body: {"url":"...","format":"720p","title":"..."}
// Returns: {"id":"..."}
func Download(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		URL    string `json:"url"`
		Format string `json:"format"`
		Title  string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := os.MkdirAll(downloadsDir, 0o755); err != nil {
		jsonError(w, "Failed to create downloads directory", http.StatusInternalServerError)
		return
	}

	jobID := fmt.Sprintf("%d", time.Now().UnixNano())
	job := &store.Job{
		ID:        jobID,
		URL:       req.URL,
		Format:    req.Format,
		Title:     req.Title,
		Status:    store.StatusPending,
		CreatedAt: time.Now(),
	}
	store.AddJob(job)

	progressCh := store.CreateProgressChan(jobID)
	go runDownload(jobID, req.URL, req.Format, progressCh)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"id": jobID})
}

// File handles GET /api/file?id=... and serves the downloaded file.
func File(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	jobID := r.URL.Query().Get("id")
	job, ok := store.GetJob(jobID)
	if !ok || job.Status != store.StatusCompleted {
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, job.FileName))
	http.ServeFile(w, r, job.FilePath)
}

// History handles GET /api/history and returns all jobs.
func History(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(store.AllJobs())
}

// -------- internal download logic --------

func buildArgs(url, format string) []string {
	outputTmpl := filepath.Join(downloadsDir, "%(title)s.%(ext)s")
	base := []string{
		"--no-playlist",
		"--progress",
		"--newline",
		"-o", outputTmpl,
	}

	var fmtArgs []string
	switch format {
	case "mp3":
		fmtArgs = []string{"-x", "--audio-format", "mp3"}
	case "1080p":
		fmtArgs = []string{"-f", "bestvideo[height<=1080][ext=mp4]+bestaudio[ext=m4a]/best[height<=1080][ext=mp4]/best[height<=1080]", "--merge-output-format", "mp4"}
	case "720p":
		fmtArgs = []string{"-f", "bestvideo[height<=720][ext=mp4]+bestaudio[ext=m4a]/best[height<=720][ext=mp4]/best[height<=720]", "--merge-output-format", "mp4"}
	case "480p":
		fmtArgs = []string{"-f", "bestvideo[height<=480][ext=mp4]+bestaudio[ext=m4a]/best[height<=480][ext=mp4]/best[height<=480]", "--merge-output-format", "mp4"}
	case "360p":
		fmtArgs = []string{"-f", "bestvideo[height<=360][ext=mp4]+bestaudio[ext=m4a]/best[height<=360][ext=mp4]/best[height<=360]", "--merge-output-format", "mp4"}
	default:
		fmtArgs = []string{"-f", "best[ext=mp4]/best", "--merge-output-format", "mp4"}
	}

	return append(append(base, fmtArgs...), url)
}

func runDownload(jobID, url, format string, progressCh chan store.ProgressEvent) {
	defer store.CloseProgressChan(jobID)

	store.UpdateJob(jobID, func(j *store.Job) { j.Status = store.StatusFetching })
	progressCh <- store.ProgressEvent{Status: store.StatusFetching, Percent: 0}

	args := buildArgs(url, format)
	log.Printf("[download] job=%s format=%s args=%v", jobID, format, args)

	cmd := exec.Command("yt-dlp", args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fail(jobID, progressCh, "Failed to create pipe: "+err.Error())
		return
	}
	cmd.Stderr = cmd.Stdout // merge stderr into stdout pipe

	if err := cmd.Start(); err != nil {
		fail(jobID, progressCh, "Failed to start yt-dlp: "+err.Error())
		return
	}

	var lastFilePath string
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		log.Printf("[yt-dlp] %s", line)

		// Capture output file path
		if m := destRe.FindStringSubmatch(line); len(m) > 1 {
			candidate := strings.TrimSpace(m[1])
			if candidate != "" {
				lastFilePath = candidate
			}
		}

		// Parse download progress percentage
		if m := progressRe.FindStringSubmatch(line); len(m) > 1 {
			pct, _ := strconv.ParseFloat(m[1], 64)

			speed := ""
			if sm := speedRe.FindStringSubmatch(line); len(sm) > 1 {
				speed = sm[1]
			}
			eta := ""
			if em := etaRe.FindStringSubmatch(line); len(em) > 1 {
				eta = em[1]
			}

			store.UpdateJob(jobID, func(j *store.Job) { j.Progress = pct })
			progressCh <- store.ProgressEvent{
				Status:  store.StatusFetching,
				Percent: pct,
				Speed:   speed,
				ETA:     eta,
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		fail(jobID, progressCh, "Download failed: "+err.Error())
		return
	}

	// Fallback: scan directory for the most recently modified file
	if lastFilePath == "" || !fileExists(lastFilePath) {
		lastFilePath = findLatestFile(downloadsDir)
	}

	fileName := filepath.Base(lastFilePath)
	store.UpdateJob(jobID, func(j *store.Job) {
		j.Status = store.StatusCompleted
		j.Progress = 100
		j.FilePath = lastFilePath
		j.FileName = fileName
	})
	progressCh <- store.ProgressEvent{Status: store.StatusCompleted, Percent: 100}
}

func fail(jobID string, ch chan store.ProgressEvent, msg string) {
	log.Printf("[download] job=%s FAILED: %s", jobID, msg)
	store.UpdateJob(jobID, func(j *store.Job) {
		j.Status = store.StatusFailed
		j.Error = msg
	})
	ch <- store.ProgressEvent{Status: store.StatusFailed, Error: msg}
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func findLatestFile(dir string) string {
	entries, _ := os.ReadDir(dir)
	var latestPath string
	var latestMod time.Time
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(latestMod) {
			latestMod = info.ModTime()
			latestPath = filepath.Join(dir, e.Name())
		}
	}
	return latestPath
}

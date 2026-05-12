package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"yt-downloader/store"
)

// Progress handles GET /api/progress?id=... as a Server-Sent Events stream.
func Progress(w http.ResponseWriter, r *http.Request) {
	jobID := r.URL.Query().Get("id")
	if jobID == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported by server", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no") // Disable nginx buffering if proxied

	// If job is already done, emit a single final event and close.
	if job, found := store.GetJob(jobID); found {
		if job.Status == store.StatusCompleted || job.Status == store.StatusFailed {
			sendEvent(w, store.ProgressEvent{
				Status:  job.Status,
				Percent: job.Progress,
				Error:   job.Error,
			})
			flusher.Flush()
			return
		}
	}

	ch, ok := store.GetProgressChan(jobID)
	if !ok {
		http.Error(w, "Job not found", http.StatusNotFound)
		return
	}

	log.Printf("[sse] client connected for job=%s", jobID)

	for {
		select {
		case event, open := <-ch:
			if !open {
				// Channel closed by goroutine — emit final status from store
				if job, found := store.GetJob(jobID); found {
					sendEvent(w, store.ProgressEvent{
						Status:  job.Status,
						Percent: job.Progress,
						Error:   job.Error,
					})
					flusher.Flush()
				}
				return
			}

			sendEvent(w, event)
			flusher.Flush()

			if event.Status == store.StatusCompleted || event.Status == store.StatusFailed {
				return
			}

		case <-r.Context().Done():
			log.Printf("[sse] client disconnected for job=%s", jobID)
			return
		}
	}
}

func sendEvent(w http.ResponseWriter, event store.ProgressEvent) {
	data, _ := json.Marshal(event)
	fmt.Fprintf(w, "data: %s\n\n", data)
}

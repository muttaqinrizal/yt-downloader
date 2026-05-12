package store

import (
	"sync"
	"time"
)

// Status represents the state of a download job.
type Status string

const (
	StatusPending   Status = "pending"
	StatusFetching  Status = "fetching"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

// ProgressEvent is sent over the SSE channel to the client.
type ProgressEvent struct {
	Status  Status  `json:"status"`
	Percent float64 `json:"percent"`
	Speed   string  `json:"speed,omitempty"`
	ETA     string  `json:"eta,omitempty"`
	Error   string  `json:"error,omitempty"`
}

// Job holds all metadata about a download.
type Job struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Format    string    `json:"format"`
	Title     string    `json:"title"`
	Thumbnail string    `json:"thumbnail"`
	FilePath  string    `json:"-"`
	FileName  string    `json:"fileName"`
	Status    Status    `json:"status"`
	Progress  float64   `json:"progress"`
	Error     string    `json:"error,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

var (
	mu   sync.RWMutex
	jobs = make(map[string]*Job)

	progressMu    sync.RWMutex
	progressChans = make(map[string]chan ProgressEvent)
)

// AddJob stores a new job.
func AddJob(job *Job) {
	mu.Lock()
	defer mu.Unlock()
	jobs[job.ID] = job
}

// GetJob retrieves a job by ID.
func GetJob(id string) (*Job, bool) {
	mu.RLock()
	defer mu.RUnlock()
	j, ok := jobs[id]
	return j, ok
}

// UpdateJob applies a mutating function to a job safely.
func UpdateJob(id string, fn func(*Job)) {
	mu.Lock()
	defer mu.Unlock()
	if j, ok := jobs[id]; ok {
		fn(j)
	}
}

// AllJobs returns a snapshot of all jobs.
func AllJobs() []*Job {
	mu.RLock()
	defer mu.RUnlock()
	list := make([]*Job, 0, len(jobs))
	for _, j := range jobs {
		list = append(list, j)
	}
	return list
}

// CreateProgressChan creates and registers a new SSE channel for a job.
func CreateProgressChan(id string) chan ProgressEvent {
	ch := make(chan ProgressEvent, 100)
	progressMu.Lock()
	progressChans[id] = ch
	progressMu.Unlock()
	return ch
}

// GetProgressChan retrieves the SSE channel for a job.
func GetProgressChan(id string) (chan ProgressEvent, bool) {
	progressMu.RLock()
	defer progressMu.RUnlock()
	ch, ok := progressChans[id]
	return ch, ok
}

// CloseProgressChan closes and removes the SSE channel for a job.
func CloseProgressChan(id string) {
	progressMu.Lock()
	defer progressMu.Unlock()
	if ch, ok := progressChans[id]; ok {
		close(ch)
		delete(progressChans, id)
	}
}

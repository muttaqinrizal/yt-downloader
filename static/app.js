/* ──────────────────────────────────────────────
   YT Downloader — Frontend Logic (app.js)
   ────────────────────────────────────────────── */

'use strict';

// ── State ──────────────────────────────────────
let currentJobId   = null;
let currentUrl     = '';
let currentTitle   = '';
let selectedFormat = '1080p';
let eventSource    = null;

// ── DOM Refs ───────────────────────────────────
const urlInput        = document.getElementById('url-input');
const urlError        = document.getElementById('url-error');
const fetchBtn        = document.getElementById('fetch-btn');
const infoCard        = document.getElementById('info-card');
const videoThumb      = document.getElementById('video-thumb');
const videoDuration   = document.getElementById('video-duration');
const videoTitle      = document.getElementById('video-title');
const videoUploader   = document.getElementById('video-uploader');
const downloadBtn     = document.getElementById('download-btn');
const progressSection = document.getElementById('progress-section');
const progressFill    = document.getElementById('progress-fill');
const progressPct     = document.getElementById('progress-pct');
const progressStatus  = document.getElementById('progress-status');
const progressSpeed   = document.getElementById('progress-speed');
const progressEta     = document.getElementById('progress-eta');
const downloadReady   = document.getElementById('download-ready');
const downloadLink    = document.getElementById('download-link');
const readyFilename   = document.getElementById('ready-filename');
const historySection  = document.getElementById('history-section');
const historyList     = document.getElementById('history-list');

// ── Enter key shortcut ─────────────────────────
urlInput.addEventListener('keydown', (e) => {
  if (e.key === 'Enter') fetchInfo();
});

// ── Fetch Video Info ───────────────────────────
async function fetchInfo() {
  const url = urlInput.value.trim();
  if (!url) {
    showError('Please paste a YouTube URL first.');
    return;
  }

  clearError();
  setFetchLoading(true);
  infoCard.classList.add('hidden');
  resetDownloadState();

  try {
    const res = await fetch(`/api/info?url=${encodeURIComponent(url)}`);
    const data = await res.json();

    if (!res.ok || data.error) {
      showError(data.error || 'Failed to fetch video info.');
      return;
    }

    currentUrl   = data.webpage_url || url;
    currentTitle = data.title;

    // Populate info card
    videoThumb.src        = data.thumbnail || '';
    videoThumb.alt        = data.title;
    videoTitle.textContent = data.title;
    videoUploader.textContent = data.uploader ? `📺 ${data.uploader}` : '';
    videoDuration.textContent = data.duration ? formatDuration(data.duration) : '';

    infoCard.classList.remove('hidden');
    infoCard.scrollIntoView({ behavior: 'smooth', block: 'nearest' });

  } catch (err) {
    showError('Network error. Is the server running?');
  } finally {
    setFetchLoading(false);
  }
}

// ── Select Format ──────────────────────────────
function selectFormat(btn) {
  document.querySelectorAll('.format-btn').forEach(b => b.classList.remove('active'));
  btn.classList.add('active');
  selectedFormat = btn.dataset.format;
}

// ── Start Download ─────────────────────────────
async function startDownload() {
  if (!currentUrl) return;

  resetDownloadState();
  downloadBtn.disabled = true;
  downloadBtn.style.opacity = '0.6';

  progressSection.classList.remove('hidden');
  setProgress(0, 'Sending request...');

  try {
    const res = await fetch('/api/download', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        url:    currentUrl,
        format: selectedFormat,
        title:  currentTitle,
      }),
    });

    const data = await res.json();
    if (!res.ok || data.error) {
      showProgressError(data.error || 'Failed to start download.');
      return;
    }

    currentJobId = data.id;
    listenProgress(currentJobId);

  } catch (err) {
    showProgressError('Network error. Check server.');
  }
}

// ── SSE Progress Listener ──────────────────────
function listenProgress(jobId) {
  if (eventSource) eventSource.close();

  setProgress(0, 'Preparing download...');
  eventSource = new EventSource(`/api/progress?id=${jobId}`);

  eventSource.onmessage = (e) => {
    const event = JSON.parse(e.data);

    switch (event.status) {
      case 'fetching':
        setProgress(event.percent || 0, buildStatusLabel(event));
        break;

      case 'completed':
        setProgress(100, '✅ Done!');
        eventSource.close();
        onDownloadComplete(jobId);
        refreshHistory();
        break;

      case 'failed':
        showProgressError(event.error || 'Download failed.');
        eventSource.close();
        refreshHistory();
        break;
    }
  };

  eventSource.onerror = () => {
    eventSource.close();
    // If the job finished, the SSE connection closes — check final state
    setTimeout(() => checkFinalStatus(jobId), 500);
  };
}

async function checkFinalStatus(jobId) {
  try {
    const jobs = await fetch('/api/history').then(r => r.json());
    const job = jobs.find(j => j.id === jobId);
    if (job && job.status === 'completed') {
      setProgress(100, '✅ Done!');
      onDownloadComplete(jobId);
      refreshHistory();
    } else if (job && job.status === 'failed') {
      showProgressError(job.error || 'Download failed.');
      refreshHistory();
    }
  } catch (_) {}
}

// ── On Download Complete ───────────────────────
function onDownloadComplete(jobId) {
  downloadReady.classList.remove('hidden');
  downloadLink.href = `/api/file?id=${jobId}`;

  // Get filename from history
  fetch('/api/history')
    .then(r => r.json())
    .then(jobs => {
      const job = jobs.find(j => j.id === jobId);
      if (job) readyFilename.textContent = job.fileName || '';
    });

  downloadBtn.disabled  = false;
  downloadBtn.style.opacity = '1';
}

// ── Refresh History Panel ──────────────────────
async function refreshHistory() {
  try {
    const jobs = await fetch('/api/history').then(r => r.json());

    // Sort newest first using createdAt
    jobs.sort((a, b) => new Date(b.createdAt) - new Date(a.createdAt));

    if (jobs.length === 0) return;

    historySection.classList.remove('hidden');
    historyList.innerHTML = '';

    jobs.forEach(job => {
      const item = createHistoryItem(job);
      historyList.appendChild(item);
    });
  } catch (_) {}
}

function createHistoryItem(job) {
  const div = document.createElement('div');
  div.className = 'history-item';

  const statusClass = {
    completed: 'status-completed',
    fetching:  'status-fetching',
    failed:    'status-failed',
    pending:   'status-pending',
  }[job.status] || 'status-pending';

  const metaText = [
    job.format ? job.format.toUpperCase() : '',
    job.status === 'completed' ? '100%' : job.status === 'failed' ? '❌ Failed' : `${Math.round(job.progress || 0)}%`,
    timeAgo(job.createdAt),
  ].filter(Boolean).join(' · ');

  div.innerHTML = `
    <div class="history-status ${statusClass}"></div>
    <div class="history-info">
      <div class="history-title">${escapeHtml(job.title || job.url || 'Unknown')}</div>
      <div class="history-meta">${metaText}</div>
    </div>
    ${job.status === 'completed' ? `
    <a class="history-dl" href="/api/file?id=${job.id}" title="Download file">
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5">
        <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/>
        <polyline points="7 10 12 15 17 10"/>
        <line x1="12" y1="15" x2="12" y2="3"/>
      </svg>
    </a>` : ''}
  `;

  return div;
}

// ── Helpers ────────────────────────────────────

function setProgress(pct, label, speed, eta) {
  progressFill.style.width = `${Math.min(pct, 100)}%`;
  progressPct.textContent  = `${Math.round(pct)}%`;
  if (label) progressStatus.textContent = label;
  progressSpeed.textContent = speed ? `⚡ ${speed}` : '';
  progressEta.textContent   = eta   ? `⏱ ${eta}`   : '';
}

function buildStatusLabel(event) {
  if (event.percent >= 100) return '✅ Finalising...';
  if (event.percent > 0) return `Downloading... ${Math.round(event.percent)}%`;
  return 'Preparing...';
}

function setFetchLoading(loading) {
  const text   = fetchBtn.querySelector('.btn-text');
  const loader = fetchBtn.querySelector('.btn-loader');
  fetchBtn.disabled = loading;
  text.classList.toggle('hidden', loading);
  loader.classList.toggle('hidden', !loading);
}

function showError(msg) {
  urlError.textContent = msg;
  urlError.classList.remove('hidden');
}
function clearError() { urlError.classList.add('hidden'); }

function showProgressError(msg) {
  progressStatus.textContent = `❌ ${msg}`;
  progressPct.textContent    = '';
  downloadBtn.disabled       = false;
  downloadBtn.style.opacity  = '1';
}

function resetDownloadState() {
  progressSection.classList.add('hidden');
  downloadReady.classList.add('hidden');
  setProgress(0, '');
  progressSpeed.textContent = '';
  progressEta.textContent   = '';
}

function formatDuration(seconds) {
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = Math.floor(seconds % 60);
  if (h > 0) return `${h}:${pad(m)}:${pad(s)}`;
  return `${m}:${pad(s)}`;
}
function pad(n) { return String(n).padStart(2, '0'); }

function escapeHtml(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

function timeAgo(isoStr) {
  const diff = Math.floor((Date.now() - new Date(isoStr)) / 1000);
  if (diff < 60)     return 'just now';
  if (diff < 3600)   return `${Math.floor(diff / 60)}m ago`;
  if (diff < 86400)  return `${Math.floor(diff / 3600)}h ago`;
  return `${Math.floor(diff / 86400)}d ago`;
}

// ── Init ───────────────────────────────────────
refreshHistory();

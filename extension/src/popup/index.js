const API_BASE = "https://phishing-sentinel-api-service.onrender.com";
const DASHBOARD_URL = "https://phishing-sentinel.netlify.app";

async function updatePopupStats() {
  const tokenObj = await chrome.storage.local.get(['sentinel_token']);
  // Clean token of any potential accidental quotes from manual/sync issues
  const token = tokenObj.sentinel_token ? tokenObj.sentinel_token.replace(/^"|"$/g, '').trim() : '';

  const statusEl = document.getElementById('conn-status');
  const scannedEl = document.getElementById('scanned-count');
  const trustEl = document.getElementById('trust-score');

  try {
    const response = await fetch(`${API_BASE}/api/stats`, {
        headers: {  
            'Authorization': `Bearer ${token}`
        }
    });

    if (response.status === 401) {
        statusEl.innerHTML = `UNAUTHORIZED <br/><span style="font-size: 8px; color: #94a3b8">Session Expired or Invalid</span>`;
        statusEl.style.background = "#450a0a";
        statusEl.style.color = "#f87171";
        statusEl.style.borderColor = "#991b1b";
        scannedEl.textContent = "—";
        trustEl.textContent = "—";
        return;
    }

    if (!response.ok) throw new Error();

    const data = await response.json();
    
    scannedEl.textContent = data.scanned.toLocaleString();
    trustEl.textContent = `${data.trustScore.toFixed(0)}%`;
    statusEl.textContent = "ONLINE";
    statusEl.style.background = "#052e16";
    statusEl.style.color = "#4ade80";
    statusEl.style.borderColor = "#15803d";
  } catch (err) {
    statusEl.innerHTML = `<a href="https://github.com/Garv767/Phishing-Sentinel/blob/main/ERRORS.md#ERR_NET_001" target="_blank" style="color: inherit; text-decoration: none;" title="View Diagnostic Data">[ERR_NET_001] OFFLINE</a>`;
    statusEl.style.background = "#450a0a";
    statusEl.style.color = "#f87171";
    statusEl.style.borderColor = "#991b1b";
  }
}

document.getElementById('launch-dashboard').addEventListener('click', (e) => {
  e.preventDefault();
  chrome.tabs.create({ url: DASHBOARD_URL });
});

// --- Privacy & protection settings ---
const enabledEl = document.getElementById('toggle-enabled');
const modeEl = document.getElementById('privacy-mode');
const hintEl = document.getElementById('privacy-hint');

const HINTS = {
  standard:
    'Pages are analyzed on your device — only a 16-value score vector plus the ' +
    'page URL is sent, never the page content.',
  strict:
    'On-device analysis only. Just the 16-value score vector and the site origin ' +
    '(no path or query string) are sent.',
};

function renderHint(mode) {
  hintEl.textContent = HINTS[mode] || HINTS.standard;
}

async function loadSettings() {
  const s = await chrome.storage.local.get(['sentinel_enabled', 'sentinel_privacy_mode']);
  // Default: protection on, standard privacy mode.
  const enabled = s.sentinel_enabled !== false;
  const mode = s.sentinel_privacy_mode || 'standard';
  enabledEl.checked = enabled;
  modeEl.value = mode;
  renderHint(mode);
}

enabledEl.addEventListener('change', () => {
  chrome.storage.local.set({ sentinel_enabled: enabledEl.checked });
});

modeEl.addEventListener('change', () => {
  chrome.storage.local.set({ sentinel_privacy_mode: modeEl.value });
  renderHint(modeEl.value);
});

loadSettings();

// Initial fetch and refresh every 5 seconds while popup is open
updatePopupStats();
setInterval(updatePopupStats, 5000);

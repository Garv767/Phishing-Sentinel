import React, { useState, useEffect } from 'react';
import { KeyRound, Plus, Trash2, Copy, Check, RefreshCw } from 'lucide-react';
import CONFIG from '../config';

const API_BASE = CONFIG.API_BASE_URL;

function authHeaders() {
  const token = localStorage.getItem('sentinel_token');
  return { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' };
}

const TIER_STYLES = {
  free: 'border-gray-500 text-gray-500',
  pro: 'border-sky-500 text-sky-500 bg-sky-50 dark:bg-sky-950/20',
  enterprise: 'border-violet-500 text-violet-500 bg-violet-50 dark:bg-violet-950/20',
};

export default function ApiKeys() {
  const [keys, setKeys] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [name, setName] = useState('');
  const [creating, setCreating] = useState(false);
  const [newKey, setNewKey] = useState(null); // plaintext key shown once
  const [copied, setCopied] = useState(false);

  const loadKeys = async () => {
    try {
      const res = await fetch(`${API_BASE}/api/keys`, { headers: authHeaders() });
      if (!res.ok) throw new Error('Failed to load keys');
      setKeys(await res.json());
      setError(null);
    } catch (e) {
      setError('Could not load API keys.');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => { loadKeys(); }, []);

  const createKey = async () => {
    setCreating(true);
    setNewKey(null);
    setCopied(false);
    try {
      const res = await fetch(`${API_BASE}/api/keys`, {
        method: 'POST',
        headers: authHeaders(),
        body: JSON.stringify({ name: name.trim() || 'Default key' }),
      });
      if (!res.ok) throw new Error('Failed to create key');
      const data = await res.json();
      setNewKey(data.key);
      setName('');
      await loadKeys();
    } catch (e) {
      setError('Could not create API key.');
    } finally {
      setCreating(false);
    }
  };

  const revokeKey = async (id) => {
    if (!window.confirm('Revoke this API key? Applications using it will stop working immediately.')) return;
    try {
      const res = await fetch(`${API_BASE}/api/keys/${id}`, { method: 'DELETE', headers: authHeaders() });
      if (!res.ok) throw new Error('Failed to revoke');
      await loadKeys();
    } catch (e) {
      setError('Could not revoke key.');
    }
  };

  const copyKey = async () => {
    try {
      await navigator.clipboard.writeText(newKey);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch (e) {
      /* clipboard may be unavailable; the key is still visible to copy manually */
    }
  };

  return (
    <div className="border border-black dark:border-[#333] mt-8">
      <div className="p-4 border-b border-black dark:border-[#333] bg-gray-100 dark:bg-[#111] flex items-center justify-between gap-3">
        <h2 className="text-sm font-black uppercase tracking-widest flex items-center gap-2">
          <KeyRound className="w-4 h-4" /> API Keys
        </h2>
        <button
          onClick={() => { setLoading(true); loadKeys(); }}
          className="text-gray-500 hover:text-black dark:hover:text-white transition-colors"
          title="Refresh"
          aria-label="Refresh keys"
        >
          <RefreshCw className="w-4 h-4" />
        </button>
      </div>

      <div className="p-4 md:p-6">
        <p className="text-xs text-gray-500 mb-4 leading-relaxed">
          Use an API key to call <span className="font-mono">POST /v1/analyze</span> with the{' '}
          <span className="font-mono">X-API-Key</span> header. Rate limits apply per plan tier.
        </p>

        {/* Create form — stacks on mobile, inline from sm up */}
        <div className="flex flex-col sm:flex-row gap-3 mb-6">
          <input
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Key name (e.g. Production server)"
            className="flex-1 min-w-0 px-4 py-3 bg-white dark:bg-[#0a0a0a] border border-black dark:border-[#444] text-sm focus:outline-none focus:ring-1 focus:ring-black dark:focus:ring-white"
          />
          <button
            onClick={createKey}
            disabled={creating}
            className="shrink-0 px-5 py-3 border-2 border-black dark:border-white font-bold uppercase tracking-widest text-xs hover:bg-black hover:text-white dark:hover:bg-white dark:hover:text-black transition-all flex items-center justify-center gap-2 disabled:opacity-50"
          >
            <Plus className="w-4 h-4" /> {creating ? 'Creating…' : 'New Key'}
          </button>
        </div>

        {/* One-time plaintext key reveal */}
        {newKey && (
          <div className="mb-6 border border-green-600 dark:border-green-500 bg-green-50 dark:bg-green-950/20 p-4">
            <p className="text-xs font-bold uppercase tracking-widest text-green-700 dark:text-green-400 mb-2">
              Copy this key now — it won't be shown again
            </p>
            <div className="flex flex-col sm:flex-row gap-2 sm:items-center">
              <code className="flex-1 min-w-0 font-mono text-xs break-all bg-white dark:bg-[#050505] border border-green-600/40 p-3">
                {newKey}
              </code>
              <button
                onClick={copyKey}
                className="shrink-0 px-4 py-3 border border-green-600 dark:border-green-500 text-green-700 dark:text-green-400 text-xs font-bold uppercase tracking-widest flex items-center justify-center gap-2 hover:bg-green-600 hover:text-white transition-all"
              >
                {copied ? <Check className="w-4 h-4" /> : <Copy className="w-4 h-4" />}
                {copied ? 'Copied' : 'Copy'}
              </button>
            </div>
          </div>
        )}

        {error && (
          <p className="text-xs font-bold uppercase tracking-widest text-red-600 dark:text-red-500 mb-4">{error}</p>
        )}

        {/* Key list */}
        {loading ? (
          <p className="text-sm font-bold uppercase tracking-widest text-gray-400 py-6 text-center">Loading…</p>
        ) : keys.length === 0 ? (
          <p className="text-sm font-bold uppercase tracking-widest text-gray-400 py-6 text-center">No API keys yet</p>
        ) : (
          <div className="divide-y dark:divide-[#222] divide-[#e5e5e5] border dark:border-[#222] border-[#e5e5e5]">
            {keys.map((k) => {
              const revoked = !!k.revoked_at;
              return (
                <div
                  key={k.id}
                  className={`flex flex-col md:flex-row md:items-center justify-between gap-3 p-4 ${revoked ? 'opacity-50' : ''}`}
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-2 flex-wrap">
                      <span className="font-bold text-sm truncate">{k.name || 'Unnamed key'}</span>
                      <span className={`px-2 py-0.5 text-[10px] font-black uppercase tracking-widest border ${TIER_STYLES[k.tier] || TIER_STYLES.free}`}>
                        {k.tier}
                      </span>
                      {revoked && (
                        <span className="px-2 py-0.5 text-[10px] font-black uppercase tracking-widest border border-red-600 text-red-600">
                          Revoked
                        </span>
                      )}
                    </div>
                    <code className="font-mono text-xs text-gray-500 break-all">{k.prefix}…</code>
                  </div>

                  <div className="flex items-center justify-between md:justify-end gap-4 shrink-0">
                    <span className="text-[10px] font-mono text-gray-400 uppercase tracking-wider">
                      {k.last_used_at ? `Used ${new Date(k.last_used_at).toLocaleDateString()}` : 'Never used'}
                    </span>
                    {!revoked && (
                      <button
                        onClick={() => revokeKey(k.id)}
                        className="text-red-600 dark:text-red-500 hover:text-black dark:hover:text-white transition-colors flex items-center gap-1 text-xs font-bold uppercase tracking-widest"
                      >
                        <Trash2 className="w-3.5 h-3.5" /> Revoke
                      </button>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}

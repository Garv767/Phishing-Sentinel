import React, { useState, useEffect, useRef } from 'react';
import { Menu, X, LogOut, User, Check } from 'lucide-react';
import CONFIG from '../config';

const API_BASE = CONFIG.API_BASE_URL;

function authHeaders() {
  const token = localStorage.getItem('sentinel_token');
  return { 'Authorization': `Bearer ${token}`, 'Content-Type': 'application/json' };
}

export default function ProfileMenu({ onLogout }) {
  const [open, setOpen] = useState(false);
  const [email, setEmail] = useState('');
  const [name, setName] = useState('');
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState(null);
  const panelRef = useRef(null);
  const buttonRef = useRef(null);

  // Load profile once.
  useEffect(() => {
    let active = true;
    (async () => {
      try {
        const res = await fetch(`${API_BASE}/api/profile`, { headers: authHeaders() });
        if (!res.ok) throw new Error();
        const data = await res.json();
        if (active) {
          setEmail(data.email || '');
          setName(data.name || '');
        }
      } catch (e) {
        /* leave fields blank; profile is non-critical */
      }
    })();
    return () => { active = false; };
  }, []);

  // Close on outside click or Escape.
  useEffect(() => {
    if (!open) return;
    const onClick = (e) => {
      if (
        panelRef.current && !panelRef.current.contains(e.target) &&
        buttonRef.current && !buttonRef.current.contains(e.target)
      ) {
        setOpen(false);
      }
    };
    const onKey = (e) => { if (e.key === 'Escape') setOpen(false); };
    document.addEventListener('mousedown', onClick);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', onClick);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  const saveName = async () => {
    setSaving(true);
    setSaved(false);
    setError(null);
    try {
      const res = await fetch(`${API_BASE}/api/profile`, {
        method: 'PUT',
        headers: authHeaders(),
        body: JSON.stringify({ name: name.trim() }),
      });
      if (!res.ok) throw new Error();
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
    } catch (e) {
      setError('Could not save name.');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="relative shrink-0">
      <button
        ref={buttonRef}
        onClick={() => setOpen((v) => !v)}
        aria-label="Account menu"
        aria-expanded={open}
        className="p-2 border border-black dark:border-white text-black dark:text-white hover:bg-black hover:text-white dark:hover:bg-white dark:hover:text-black transition-all"
      >
        {open ? <X className="w-4 h-4" /> : <Menu className="w-4 h-4" />}
      </button>

      {open && (
        <div
          ref={panelRef}
          className="absolute right-0 mt-2 w-72 max-w-[calc(100vw-2rem)] z-50 bg-white dark:bg-[#0a0a0a] border border-black dark:border-[#333] shadow-xl"
        >
          <div className="p-4 border-b border-black dark:border-[#333] bg-gray-100 dark:bg-[#111] flex items-center gap-2">
            <User className="w-4 h-4" />
            <span className="text-xs font-black uppercase tracking-widest">Account</span>
          </div>

          <div className="p-4 space-y-4">
            <div>
              <label className="block text-[10px] font-bold uppercase tracking-widest text-gray-500 mb-1">Email</label>
              <p className="text-sm font-mono break-all text-gray-700 dark:text-gray-300">{email || '—'}</p>
            </div>

            <div>
              <label className="block text-[10px] font-bold uppercase tracking-widest text-gray-500 mb-1">Display name</label>
              <div className="flex gap-2">
                <input
                  type="text"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  maxLength={80}
                  placeholder="Your name"
                  className="flex-1 min-w-0 px-3 py-2 bg-white dark:bg-[#050505] border border-black dark:border-[#444] text-sm focus:outline-none focus:ring-1 focus:ring-black dark:focus:ring-white"
                />
                <button
                  onClick={saveName}
                  disabled={saving}
                  className="shrink-0 px-3 py-2 border border-black dark:border-white text-xs font-bold uppercase tracking-widest hover:bg-black hover:text-white dark:hover:bg-white dark:hover:text-black transition-all disabled:opacity-50 flex items-center gap-1"
                >
                  {saved ? <Check className="w-3.5 h-3.5" /> : null}
                  {saving ? '…' : saved ? 'Saved' : 'Save'}
                </button>
              </div>
              {error && <p className="mt-1 text-[10px] font-bold uppercase tracking-widest text-red-600 dark:text-red-500">{error}</p>}
            </div>
          </div>

          <div className="p-4 border-t border-black dark:border-[#333]">
            <button
              onClick={onLogout}
              className="w-full px-4 py-2 border border-red-600 text-red-600 dark:border-red-500 dark:text-red-500 hover:bg-red-600 hover:text-white dark:hover:bg-red-500 transition-all text-xs font-bold uppercase tracking-widest flex items-center justify-center gap-2"
            >
              <LogOut className="w-3.5 h-3.5" /> Logout
            </button>
          </div>
        </div>
      )}
    </div>
  );
}

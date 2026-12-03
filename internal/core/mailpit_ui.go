package core

const mailpitWebUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Mailpit — Darius DB (Lite Version 0.1.6)</title>
  <link rel="icon" type="image/svg+xml" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 32 32'%3E%3Cdefs%3E%3ClinearGradient id='g' x1='0' y1='0' x2='1' y2='1'%3E%3Cstop offset='0' stop-color='%230f2942'/%3E%3Cstop offset='1' stop-color='%230d9488'/%3E%3C/linearGradient%3E%3C/defs%3E%3Crect width='32' height='32' rx='8' fill='url(%23g)'/%3E%3Cellipse cx='16' cy='10' rx='8' ry='3' fill='%23ffffff'/%3E%3Cpath d='M8 12v4.5c0 1.65 3.58 3 8 3s8-1.35 8-3V12c0 1.65-3.58 3-8 3s-8-1.35-8-3z' fill='%23d7f6f2'/%3E%3Cpath d='M8 18.2v4.3c0 1.65 3.58 3 8 3s8-1.35 8-3v-4.3c0 1.65-3.58 3-8 3s-8-1.35-8-3z' fill='%23bcebe5'/%3E%3Ccircle cx='24.8' cy='24.8' r='2.7' fill='%2334d399' stroke='%230f172a' stroke-width='1.4'/%3E%3C/svg%3E" />
  <style>
    :root {
      --bg: #080e1a;
      --bg-canvas: #0b1324;
      --panel: #111b2e;
      --panel-elev: #17233a;
      --subtle: #0c1425;
      --hover: rgba(20, 184, 166, 0.08);
      --active: rgba(20, 184, 166, 0.14);
      --border: rgba(148, 163, 184, 0.16);
      --border-strong: rgba(148, 163, 184, 0.28);
      --text: #eaf1fb;
      --text-soft: #cbd5e1;
      --muted: #8aa0bd;
      --accent: #14b8a6;
      --accent-hover: #2dd4bf;
      --accent-ink: #032624;
      --green: #22c55e;
      --blue: #38bdf8;
      --amber: #f59e0b;
      --danger: #ef4444;
      --danger-soft: rgba(239, 68, 68, 0.14);
      --danger-text: #fca5a5;
      --shadow: 0 12px 32px rgba(2, 6, 23, 0.45);
      --code-bg: #0a1020;
    }
    :root[data-theme="light"] {
      --bg: #f1f5f9;
      --bg-canvas: #e2e8f0;
      --panel: #ffffff;
      --panel-elev: #f8fafc;
      --subtle: #f8fafc;
      --hover: rgba(13, 148, 136, 0.07);
      --active: rgba(13, 148, 136, 0.13);
      --border: rgba(15, 23, 42, 0.11);
      --border-strong: rgba(15, 23, 42, 0.2);
      --text: #0f172a;
      --text-soft: #334155;
      --muted: #64748b;
      --accent: #0d9488;
      --accent-hover: #0f766e;
      --accent-ink: #ffffff;
      --green: #16a34a;
      --blue: #0284c7;
      --amber: #d97706;
      --danger: #dc2626;
      --danger-soft: rgba(220, 38, 38, 0.1);
      --danger-text: #b91c1c;
      --shadow: 0 10px 28px rgba(15, 23, 42, 0.1);
      --code-bg: #f8fafc;
    }

    * { box-sizing: border-box; }
    html, body { height: 100%; margin: 0; }
    body {
      display: flex;
      flex-direction: column;
      font-family: "Segoe UI", system-ui, -apple-system, sans-serif;
      background: var(--bg);
      color: var(--text);
      overflow: hidden;
    }

    /* Header */
    header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 14px;
      padding: 10px 18px;
      background: var(--panel);
      border-bottom: 1px solid var(--border);
      flex: 0 0 auto;
    }
    .brand { display: flex; align-items: center; gap: 10px; min-width: 0; }
    .brand-title { font-size: 15px; font-weight: 700; letter-spacing: -0.01em; white-space: nowrap; }
    .brand-sub { font-size: 11.5px; color: var(--muted); white-space: nowrap; }
    .pill {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 4px 10px;
      border-radius: 999px;
      font-size: 11.5px;
      font-weight: 600;
      border: 1px solid transparent;
      white-space: nowrap;
    }
    .pill.smtp {
      background: rgba(34, 197, 94, 0.13);
      color: var(--green);
      border-color: rgba(34, 197, 94, 0.28);
      cursor: pointer;
    }
    .pill.smtp:hover { filter: brightness(1.1); }
    .pill.count {
      background: var(--panel-elev);
      color: var(--text-soft);
      border-color: var(--border);
    }
    .dot-live {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: var(--green);
      box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.22);
    }
    .actions { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; }
    .btn {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      background: var(--accent);
      color: var(--accent-ink);
      font-weight: 600;
      border: 1px solid transparent;
      border-radius: 8px;
      padding: 6px 12px;
      font-size: 12.5px;
      cursor: pointer;
      transition: background 0.15s, border-color 0.15s, transform 0.08s;
      text-decoration: none;
      white-space: nowrap;
    }
    .btn:hover { background: var(--accent-hover); }
    .btn:active { transform: translateY(1px); }
    .btn.secondary {
      background: var(--panel-elev);
      color: var(--text);
      border-color: var(--border);
    }
    .btn.secondary:hover { border-color: var(--border-strong); background: var(--hover); }
    .btn.danger {
      background: var(--danger-soft);
      color: var(--danger-text);
      border-color: rgba(239, 68, 68, 0.3);
    }
    .btn.danger:hover { background: rgba(239, 68, 68, 0.24); }
    .btn.sm { padding: 4px 9px; font-size: 11.5px; border-radius: 6px; }
    .btn.icon-only { padding: 6px 9px; }

    /* Main Layout */
    main {
      flex: 1;
      display: grid;
      grid-template-columns: 356px 1fr;
      min-height: 0;
    }
    @media (max-width: 900px) {
      main { grid-template-columns: 270px 1fr; }
    }

    /* Sidebar */
    .sidebar {
      display: flex;
      flex-direction: column;
      border-right: 1px solid var(--border);
      background: var(--subtle);
      min-height: 0;
    }
    .sidebar-top {
      padding: 12px;
      border-bottom: 1px solid var(--border);
      display: flex;
      flex-direction: column;
      gap: 8px;
      background: var(--panel);
    }
    .search-wrap { position: relative; }
    .search-input {
      width: 100%;
      padding: 7px 10px 7px 31px;
      border-radius: 8px;
      border: 1px solid var(--border);
      background: var(--subtle);
      color: var(--text);
      font-size: 12.5px;
      outline: none;
    }
    .search-input:focus { border-color: var(--accent); }
    .search-ico {
      position: absolute;
      left: 10px;
      top: 50%;
      transform: translateY(-50%);
      font-size: 12.5px;
      color: var(--muted);
      pointer-events: none;
    }
    .filter-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 6px;
    }
    .filter-pills { display: flex; gap: 4px; }
    .fpill {
      border: 1px solid var(--border);
      background: transparent;
      color: var(--muted);
      font-size: 11.5px;
      font-weight: 600;
      padding: 3px 9px;
      border-radius: 999px;
      cursor: pointer;
    }
    .fpill.active {
      background: var(--active);
      color: var(--accent);
      border-color: rgba(20, 184, 166, 0.4);
    }
    .link-btn {
      background: none;
      border: none;
      color: var(--muted);
      font-size: 11.5px;
      cursor: pointer;
      padding: 2px 4px;
    }
    .link-btn:hover { color: var(--accent); }

    .select-bar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 8px;
      padding: 7px 12px;
      background: var(--panel-elev);
      border-bottom: 1px solid var(--border);
      min-height: 36px;
    }
    .sel-all-lbl {
      display: inline-flex;
      align-items: center;
      gap: 7px;
      font-size: 12px;
      font-weight: 600;
      color: var(--text-soft);
      cursor: pointer;
      user-select: none;
    }
    .sel-actions {
      display: flex;
      align-items: center;
      gap: 5px;
    }
    .chk {
      width: 15px;
      height: 15px;
      accent-color: var(--accent);
      cursor: pointer;
      margin: 0;
      flex: 0 0 auto;
    }

    .list-pane {
      flex: 1;
      overflow-y: auto;
      min-height: 0;
    }
    .msg-item {
      position: relative;
      display: grid;
      grid-template-columns: 18px 34px 1fr;
      align-items: start;
      gap: 9px;
      padding: 12px 12px 12px 12px;
      border-bottom: 1px solid var(--border);
      cursor: pointer;
      transition: background 0.12s;
    }
    .msg-item .chk { margin-top: 10px; }
    .msg-item:hover { background: var(--hover); }
    .msg-item.selected { background: rgba(20, 184, 166, 0.11); }
    .msg-item.active {
      background: var(--active);
      box-shadow: inset 3px 0 0 var(--accent);
    }
    .avatar {
      width: 34px;
      height: 34px;
      border-radius: 10px;
      background: linear-gradient(135deg, #0f2942, #0d9488);
      color: #ffffff;
      display: flex;
      align-items: center;
      justify-content: center;
      font-weight: 700;
      font-size: 12.5px;
      margin-top: 2px;
      position: relative;
    }
    .unread-dot {
      position: absolute;
      top: -3px;
      right: -3px;
      width: 9px;
      height: 9px;
      border-radius: 50%;
      background: var(--accent);
      border: 2px solid var(--subtle);
    }
    .msg-col { min-width: 0; }
    .msg-row1 {
      display: flex;
      align-items: baseline;
      justify-content: space-between;
      gap: 8px;
      margin-bottom: 3px;
    }
    .msg-from {
      font-size: 12px;
      color: var(--text-soft);
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .msg-item.unread .msg-from,
    .msg-item.unread .msg-subj { font-weight: 700; color: var(--text); }
    .msg-time { font-size: 11px; color: var(--muted); flex: 0 0 auto; }
    .msg-subj {
      font-size: 13px;
      font-weight: 600;
      color: var(--text);
      line-height: 1.35;
      margin-bottom: 4px;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }
    .msg-row3 {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 6px;
      font-size: 11px;
      color: var(--muted);
    }
    .msg-to {
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .msg-badges { display: inline-flex; gap: 4px; flex: 0 0 auto; }
    .tag {
      font-size: 10px;
      font-weight: 700;
      padding: 1px 6px;
      border-radius: 4px;
      background: var(--panel-elev);
      border: 1px solid var(--border);
      color: var(--muted);
      text-transform: uppercase;
    }
    .tag.html { color: var(--accent); border-color: rgba(20, 184, 166, 0.35); background: rgba(20, 184, 166, 0.1); }
    .tag.att { color: var(--amber); border-color: rgba(245, 158, 11, 0.35); background: rgba(245, 158, 11, 0.1); }
    .msg-del {
      position: absolute;
      top: 8px;
      right: 8px;
      opacity: 0;
      background: var(--panel);
      border: 1px solid var(--border);
      color: var(--muted);
      border-radius: 6px;
      width: 22px;
      height: 22px;
      font-size: 11px;
      cursor: pointer;
      display: flex;
      align-items: center;
      justify-content: center;
    }
    .msg-item:hover .msg-del { opacity: 1; }
    .msg-del:hover { color: var(--danger-text); border-color: rgba(239, 68, 68, 0.4); background: var(--danger-soft); }

    /* Viewer Pane */
    .view-pane {
      display: flex;
      flex-direction: column;
      min-height: 0;
      min-width: 0;
      background: var(--bg);
    }
    .empty {
      margin: auto;
      text-align: center;
      color: var(--muted);
      padding: 48px 24px;
      max-width: 440px;
      font-size: 13.5px;
      line-height: 1.65;
    }
    .empty-icon { font-size: 40px; margin-bottom: 12px; opacity: 0.85; }
    .empty code {
      background: var(--panel);
      border: 1px solid var(--border);
      padding: 2px 7px;
      border-radius: 5px;
      color: var(--accent);
      font-size: 12.5px;
    }

    /* Message Header Card */
    .msg-hdr {
      padding: 16px 22px 14px;
      background: var(--panel);
      border-bottom: 1px solid var(--border);
      flex: 0 0 auto;
    }
    .msg-hdr-top {
      display: flex;
      align-items: flex-start;
      justify-content: space-between;
      gap: 14px;
      margin-bottom: 10px;
    }
    .msg-hdr-subj {
      margin: 0;
      font-size: 18px;
      font-weight: 700;
      line-height: 1.3;
      color: var(--text);
      word-break: break-word;
    }
    .msg-hdr-actions { display: flex; gap: 6px; flex: 0 0 auto; }
    .meta-grid {
      display: grid;
      grid-template-columns: 62px 1fr;
      gap: 4px 10px;
      font-size: 12.5px;
      line-height: 1.5;
    }
    .meta-k { color: var(--muted); font-weight: 600; }
    .meta-v { color: var(--text-soft); word-break: break-word; display: flex; flex-wrap: wrap; align-items: center; gap: 6px; }
    .addr-chip {
      display: inline-flex;
      align-items: center;
      background: var(--panel-elev);
      border: 1px solid var(--border);
      border-radius: 6px;
      padding: 1px 8px;
      font-size: 12px;
      color: var(--text);
    }
    .att-bar {
      display: flex;
      flex-wrap: wrap;
      gap: 8px;
      margin-top: 10px;
      padding-top: 10px;
      border-top: 1px dashed var(--border);
    }
    .att-chip {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 4px 10px;
      border-radius: 8px;
      background: var(--panel-elev);
      border: 1px solid var(--border);
      color: var(--text);
      font-size: 12px;
      text-decoration: none;
    }
    .att-chip:hover { border-color: var(--accent); color: var(--accent); }

    /* Tabs & Device Switcher Toolbar */
    .view-bar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      padding: 8px 22px;
      background: var(--subtle);
      border-bottom: 1px solid var(--border);
      flex: 0 0 auto;
      flex-wrap: wrap;
    }
    .tabs { display: flex; gap: 4px; flex-wrap: wrap; }
    .tab {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      padding: 6px 12px;
      border-radius: 8px;
      border: 1px solid transparent;
      background: transparent;
      color: var(--muted);
      font-size: 12.5px;
      font-weight: 600;
      cursor: pointer;
    }
    .tab:hover { color: var(--text); background: var(--hover); }
    .tab.active {
      background: var(--panel);
      color: var(--accent);
      border-color: var(--border-strong);
    }
    .tab-badge {
      font-size: 10.5px;
      padding: 0 6px;
      border-radius: 99px;
      background: var(--panel-elev);
      color: var(--muted);
    }
    .tab.active .tab-badge { background: rgba(20, 184, 166, 0.18); color: var(--accent); }

    .view-tools { display: flex; align-items: center; gap: 6px; }
    .seg {
      display: inline-flex;
      background: var(--panel);
      border: 1px solid var(--border);
      border-radius: 8px;
      padding: 2px;
      gap: 2px;
    }
    .seg button {
      border: none;
      background: transparent;
      color: var(--muted);
      font-size: 11.5px;
      font-weight: 600;
      padding: 4px 9px;
      border-radius: 6px;
      cursor: pointer;
    }
    .seg button.active {
      background: var(--accent);
      color: var(--accent-ink);
    }

    /* Body Stage */
    .stage {
      flex: 1;
      min-height: 0;
      overflow: auto;
      background: var(--bg-canvas);
      padding: 18px 22px;
      display: flex;
      flex-direction: column;
    }
    .stage.html-stage {
      align-items: center;
      padding: 18px;
    }
    .iframe-shell {
      width: 100%;
      flex: 1;
      min-height: 540px;
      background: #ffffff;
      border-radius: 12px;
      border: 1px solid var(--border-strong);
      box-shadow: var(--shadow);
      overflow: hidden;
      transition: width 0.2s ease;
      display: flex;
      flex-direction: column;
    }
    .iframe-shell.tablet { width: 768px; max-width: 100%; }
    .iframe-shell.mobile { width: 390px; max-width: 100%; border-radius: 22px; border-width: 4px; }
    .email-frame {
      width: 100%;
      flex: 1;
      border: 0;
      background: #ffffff;
      display: block;
    }

    .text-card, .code-card, .table-card {
      background: var(--panel);
      border: 1px solid var(--border);
      border-radius: 12px;
      padding: 18px 20px;
      max-width: 980px;
      width: 100%;
      margin: 0 auto;
    }
    .text-body {
      white-space: pre-wrap;
      word-break: break-word;
      font-family: "Segoe UI", system-ui, sans-serif;
      font-size: 14px;
      line-height: 1.7;
      color: var(--text);
    }
    .text-body a { color: var(--accent); word-break: break-all; }
    .code-head {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 10px;
      padding-bottom: 8px;
      border-bottom: 1px solid var(--border);
      font-size: 12px;
      color: var(--muted);
    }
    .code-pre {
      margin: 0;
      white-space: pre-wrap;
      word-break: break-word;
      font-family: Consolas, "Cascadia Code", monospace;
      font-size: 12.5px;
      line-height: 1.6;
      color: var(--text-soft);
      background: var(--code-bg);
      padding: 14px;
      border-radius: 8px;
      border: 1px solid var(--border);
    }
    table.kv {
      width: 100%;
      border-collapse: collapse;
      font-size: 12.5px;
    }
    table.kv th, table.kv td {
      text-align: left;
      padding: 8px 10px;
      border-bottom: 1px solid var(--border);
      vertical-align: top;
    }
    table.kv th {
      width: 210px;
      color: var(--accent);
      font-family: Consolas, monospace;
      font-weight: 600;
    }
    table.kv td { color: var(--text-soft); word-break: break-all; }
    table.kv tr:last-child th, table.kv tr:last-child td { border-bottom: none; }

    .link-list { display: flex; flex-direction: column; gap: 10px; }
    .link-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      padding: 12px 14px;
      border-radius: 10px;
      background: var(--panel-elev);
      border: 1px solid var(--border);
    }
    .link-info { min-width: 0; flex: 1; }
    .link-label { font-size: 13px; font-weight: 600; color: var(--text); margin-bottom: 3px; }
    .link-url { font-family: Consolas, monospace; font-size: 12px; color: var(--accent); word-break: break-all; }
    .link-acts { display: flex; gap: 6px; flex: 0 0 auto; }

    /* SMTP Config Modal */
    .modal-bg {
      position: fixed;
      inset: 0;
      background: rgba(2, 6, 23, 0.65);
      display: none;
      align-items: center;
      justify-content: center;
      z-index: 50;
      padding: 16px;
    }
    .modal-bg.open { display: flex; }
    .modal {
      width: 520px;
      max-width: 100%;
      background: var(--panel);
      border: 1px solid var(--border-strong);
      border-radius: 14px;
      padding: 20px;
      box-shadow: var(--shadow);
    }
    .modal h3 { margin: 0 0 6px; font-size: 16px; }
    .modal p { margin: 0 0 14px; font-size: 12.5px; color: var(--muted); }

    /* Toast */
    .toast {
      position: fixed;
      right: 18px;
      bottom: 18px;
      background: var(--panel-elev);
      color: var(--text);
      border: 1px solid var(--accent);
      border-radius: 10px;
      padding: 9px 14px;
      font-size: 12.5px;
      font-weight: 600;
      box-shadow: var(--shadow);
      opacity: 0;
      transform: translateY(8px);
      pointer-events: none;
      transition: opacity 0.18s, transform 0.18s;
      z-index: 60;
    }
    .toast.show { opacity: 1; transform: translateY(0); }
  </style>
</head>
<body>
  <header>
    <div class="brand">
      <svg viewBox="0 0 32 32" width="28" height="28" aria-hidden="true" style="flex:0 0 auto;border-radius:8px"><defs><linearGradient id="mpGrad" x1="0" y1="0" x2="1" y2="1"><stop offset="0%" stop-color="#0f2942"/><stop offset="100%" stop-color="#0d9488"/></linearGradient></defs><rect width="32" height="32" rx="8" fill="url(#mpGrad)"/><ellipse cx="16" cy="10" rx="8" ry="3" fill="#fff"/><path d="M8 12v4.5c0 1.65 3.58 3 8 3s8-1.35 8-3V12c0 1.65-3.58 3-8 3s-8-1.35-8-3z" fill="#d7f6f2"/><path d="M8 18.2v4.3c0 1.65 3.58 3 8 3s8-1.35 8-3v-4.3c0 1.65-3.58 3-8 3s-8-1.35-8-3z" fill="#bcebe5"/><circle cx="24.8" cy="24.8" r="2.7" fill="#34d399" stroke="#0f172a" stroke-width="1.4"/></svg>
      <div>
        <div class="brand-title">Mailpit — Darius DB</div>
        <div class="brand-sub">Local Email Capture &amp; HTML Preview</div>
      </div>
      <span class="pill smtp" id="smtpBadge" title="Click to copy Laravel / PHP SMTP settings"><span class="dot-live"></span><span id="smtpText">SMTP 127.0.0.1:1025</span></span>
      <span class="pill count" id="inboxCount">0 messages</span>
    </div>
    <div class="actions">
      <button class="btn secondary icon-only" id="btnTheme" title="Toggle Dark / Light UI">🌙</button>
      <button class="btn" id="btnTest">✉ Send Test Email</button>
      <button class="btn secondary" id="btnRefresh">↻ Refresh</button>
      <button class="btn danger" id="btnClear">🗑 Clear Inbox</button>
    </div>
  </header>

  <main>
    <aside class="sidebar">
      <div class="sidebar-top">
        <div class="search-wrap">
          <span class="search-ico">🔍</span>
          <input class="search-input" id="searchBox" type="search" placeholder="Search subject, sender, recipient..." />
        </div>
        <div class="filter-row">
          <div class="filter-pills" id="filterPills">
            <button class="fpill active" data-filter="all">All</button>
            <button class="fpill" data-filter="unread">Unread</button>
            <button class="fpill" data-filter="html">HTML</button>
          </div>
          <button class="link-btn" id="btnMarkAll">Mark all read</button>
        </div>
      </div>
      <div class="select-bar" id="selectBar">
        <label class="sel-all-lbl">
          <input type="checkbox" class="chk" id="chkSelectAll" />
          <span id="selAllText">Select all</span>
        </label>
        <div class="sel-actions" id="selActions" style="display:none">
          <button class="btn sm secondary" id="btnMarkSel" title="Mark selected emails read">✓ Read</button>
          <button class="btn sm danger" id="btnDelSel" title="Delete selected emails">🗑 Delete</button>
          <button class="btn sm secondary" id="btnClearSel" title="Clear selection">✕</button>
        </div>
      </div>
      <div class="list-pane" id="msgList"></div>
    </aside>

    <section class="view-pane" id="msgView">
      <div class="empty">
        <div class="empty-icon">📬</div>
        <div>Select an email on the left or click <strong>✉ Send Test Email</strong> to test local SMTP capture on <code>127.0.0.1:1025</code>.</div>
      </div>
    </section>
  </main>

  <div class="modal-bg" id="smtpModal">
    <div class="modal">
      <h3>SMTP Connection Settings</h3>
      <p>Point Laravel, PHP, ASP.NET, Node.js, or Python at this local Mailpit SMTP server to capture outgoing emails with full HTML &amp; CSS preview.</p>
      <div class="code-head">
        <span>Laravel (.env)</span>
        <button class="btn sm secondary" id="btnCopyEnv">📋 Copy .env</button>
      </div>
      <pre class="code-pre" id="smtpEnvCode"></pre>
      <div style="display:flex;justify-content:flex-end;margin-top:14px">
        <button class="btn secondary" id="btnCloseModal">Close</button>
      </div>
    </div>
  </div>

  <div class="toast" id="toast"></div>

  <script>
    (() => {
      let messages = [];
      let smtpPort = 1025;
      let activeId = "";
      let activeTab = "html";
      let activeViewport = "desktop";
      let activeFilter = "all";
      let searchQuery = "";
      let selectedIds = new Set();
      let lastCheckedId = "";
      let lastListSig = "";
      let lastRenderSig = "";

      const $ = (id) => document.getElementById(id);
      const esc = (s) => String(s || "")
        .replace(/&/g, "&amp;")
        .replace(/</g, "&lt;")
        .replace(/>/g, "&gt;")
        .replace(/"/g, "&quot;")
        .replace(/'/g, "&#39;");

      function toast(msg) {
        const el = $("toast");
        el.textContent = msg;
        el.classList.add("show");
        clearTimeout(el._t);
        el._t = setTimeout(() => el.classList.remove("show"), 2000);
      }

      async function copyText(txt, label) {
        try {
          await navigator.clipboard.writeText(txt);
          toast("Copied " + label);
        } catch {
          const ta = document.createElement("textarea");
          ta.value = txt;
          document.body.appendChild(ta);
          ta.select();
          document.execCommand("copy");
          ta.remove();
          toast("Copied " + label);
        }
      }

      function applyTheme(t) {
        document.documentElement.dataset.theme = t;
        $("btnTheme").textContent = t === "light" ? "☀" : "🌙";
        try { localStorage.setItem("dariusdb.mailpit.theme", t); } catch {}
      }
      applyTheme((() => {
        try { return localStorage.getItem("dariusdb.mailpit.theme") || "dark"; } catch { return "dark"; }
      })());

      function fmtBytes(n) {
        if (!n || n < 1024) return (n || 0) + " B";
        if (n < 1048576) return (n / 1024).toFixed(1) + " KB";
        return (n / 1048576).toFixed(2) + " MB";
      }

      function senderName(from) {
        const s = String(from || "").trim();
        const m = s.match(/^"?([^"<]+)"?\s*</);
        if (m && m[1].trim()) return m[1].trim();
        return s.replace(/[<>]/g, "") || "Unknown";
      }

      function initials(from) {
        const name = senderName(from);
        const parts = name.split(/[\s@._-]+/).filter(Boolean);
        if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
        return name.slice(0, 2).toUpperCase() || "?";
      }

      function extractLinks(m) {
        const found = [];
        const seen = new Set();
        if (m.html) {
          try {
            const doc = new DOMParser().parseFromString(m.html, "text/html");
            doc.querySelectorAll("a[href]").forEach((a) => {
              const href = (a.getAttribute("href") || "").trim();
              if (!href || href.startsWith("#") || /^javascript:/i.test(href) || seen.has(href)) return;
              seen.add(href);
              const label = (a.textContent || "").replace(/\s+/g, " ").trim() || href;
              found.push({ label, href });
            });
          } catch {}
        }
        const srcText = m.text || m.body || "";
        const re = /https?:\/\/[^\s<>()\[\]"']+/g;
        let match;
        while ((match = re.exec(srcText)) !== null) {
          const href = match[0].replace(/[.,;:!?)]+$/, "");
          if (!seen.has(href)) {
            seen.add(href);
            found.push({ label: href, href });
          }
        }
        return found;
      }

      function linkifyText(txt) {
        const escaped = esc(txt);
        return escaped.replace(/(https?:\/\/[^\s<>"')]+)/g, (url) =>
          '<a href="' + url + '" target="_blank" rel="noopener noreferrer">' + url + '</a>'
        );
      }

      function prepareEmailHTML(html) {
        const baseTag = '<base target="_blank">';
        if (/<head[\s>]/i.test(html)) {
          return html.replace(/<head([^>]*)>/i, "<head$1>" + baseTag);
        }
        if (/<html[\s>]/i.test(html)) {
          return html.replace(/<html([^>]*)>/i, "<html$1><head>" + baseTag + "</head>");
        }
        return '<!DOCTYPE html><html><head><meta charset="UTF-8">' + baseTag +
          '<style>body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;margin:20px;color:#1e293b;line-height:1.6;}</style></head><body>' +
          html + "</body></html>";
      }

      function filteredMessages() {
        const q = searchQuery.trim().toLowerCase();
        return messages.filter((m) => {
          if (activeFilter === "unread" && m.read) return false;
          if (activeFilter === "html" && !m.html) return false;
          if (!q) return true;
          const hay = [m.subject, m.from, (m.to || []).join(" "), m.text || m.body || ""].join(" ").toLowerCase();
          return hay.includes(q);
        });
      }

      async function markRead(id) {
        const m = messages.find((x) => x.id === id);
        if (!m || m.read) return;
        m.read = true;
        updateCounts();
        try {
          await fetch("/api/mark-read", {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ id }),
          });
        } catch {}
      }

      function syncSelectBar(visibleList) {
        const chk = $("chkSelectAll");
        const lbl = $("selAllText");
        const acts = $("selActions");
        const delBtn = $("btnDelSel");
        const totalVis = visibleList.length;
        const selVis = visibleList.filter((m) => selectedIds.has(m.id)).length;
        const selTotal = selectedIds.size;

        chk.disabled = totalVis === 0;
        chk.checked = totalVis > 0 && selVis === totalVis;
        chk.indeterminate = selVis > 0 && selVis < totalVis;

        if (selTotal > 0) {
          lbl.textContent = selTotal + " selected";
          acts.style.display = "flex";
          delBtn.textContent = "🗑 Delete (" + selTotal + ")";
        } else {
          lbl.textContent = totalVis > 0 ? "Select all (" + totalVis + ")" : "Select all";
          acts.style.display = "none";
        }
      }

      function updateCounts() {
        const total = messages.length;
        const unread = messages.filter((m) => !m.read).length;
        $("inboxCount").textContent = total + (total === 1 ? " message" : " messages") + (unread > 0 ? " · " + unread + " unread" : "");
      }

      async function load(force) {
        try {
          const r = await fetch("/api/messages");
          const data = await r.json();
          messages = data.messages || [];
          const validIds = new Set(messages.map((m) => m.id));
          for (const id of Array.from(selectedIds)) {
            if (!validIds.has(id)) selectedIds.delete(id);
          }
          smtpPort = data.smtpPort || 1025;
          $("smtpText").textContent = "SMTP 127.0.0.1:" + smtpPort;
          $("smtpEnvCode").textContent =
            "MAIL_MAILER=smtp\nMAIL_HOST=127.0.0.1\nMAIL_PORT=" + smtpPort + "\nMAIL_USERNAME=null\nMAIL_PASSWORD=null\nMAIL_ENCRYPTION=null\nMAIL_FROM_ADDRESS=\"hello@example.com\"";
          updateCounts();
          const selSig = Array.from(selectedIds).sort().join(",");
          const sig = messages.map((m) => m.id + ":" + (m.read ? 1 : 0) + ":" + (m.html ? 1 : 0)).join("|") + "::" + activeFilter + "::" + searchQuery + "::" + selSig;
          if (force || sig !== lastListSig) {
            lastListSig = sig;
            renderList();
          }
        } catch {}
      }

      function renderList() {
        const list = filteredMessages();
        syncSelectBar(list);
        const el = $("msgList");
        if (!list.length) {
          el.innerHTML = messages.length
            ? '<div class="empty">No emails match your filter.</div>'
            : '<div class="empty"><div class="empty-icon">📭</div>Inbox is empty.<br><br>Send mail to <code>127.0.0.1:' + smtpPort + '</code> or click <strong>Send Test Email</strong>.</div>';
          if (!messages.length) {
            activeId = "";
            lastRenderSig = "";
            $("msgView").innerHTML = '<div class="empty"><div class="empty-icon">📬</div>No email selected.</div>';
          }
          return;
        }
        if (!activeId || !list.some((m) => m.id === activeId)) {
          activeId = list[0].id;
          const first = list[0];
          activeTab = first.html ? "html" : "text";
        }
        el.innerHTML = list.map((m) => {
          const timePart = (m.date || "").split(" ")[1] || m.date || "";
          const attCount = (m.attachments || []).filter((a) => !a.inline).length;
          const isSel = selectedIds.has(m.id);
          return (
            '<div class="msg-item ' + (m.id === activeId ? "active " : "") + (isSel ? "selected " : "") + (!m.read ? "unread" : "") + '" data-id="' + esc(m.id) + '">' +
              '<input type="checkbox" class="chk" data-chk="' + esc(m.id) + '" ' + (isSel ? "checked" : "") + ' title="Select email (Shift+click for range)" />' +
              '<div class="avatar">' + esc(initials(m.from)) + (!m.read ? '<span class="unread-dot"></span>' : "") + '</div>' +
              '<div class="msg-col">' +
                '<div class="msg-row1">' +
                  '<span class="msg-from">' + esc(senderName(m.from)) + '</span>' +
                  '<span class="msg-time">' + esc(timePart) + '</span>' +
                '</div>' +
                '<div class="msg-subj">' + esc(m.subject) + '</div>' +
                '<div class="msg-row3">' +
                  '<span class="msg-to">To: ' + esc((m.to || []).join(", ")) + '</span>' +
                  '<span class="msg-badges">' +
                    (m.html ? '<span class="tag html">HTML</span>' : '<span class="tag">TXT</span>') +
                    (attCount > 0 ? '<span class="tag att">📎 ' + attCount + '</span>' : '') +
                  '</span>' +
                '</div>' +
              '</div>' +
              '<button class="msg-del" data-del="' + esc(m.id) + '" title="Delete email">✕</button>' +
            '</div>'
          );
        }).join("");
        renderView();
      }

      function renderView(force) {
        const m = messages.find((x) => x.id === activeId);
        const el = $("msgView");
        if (!m) {
          lastRenderSig = "";
          el.innerHTML = '<div class="empty"><div class="empty-icon">📬</div>Select an email to preview.</div>';
          return;
        }
        if (activeTab === "html" && !m.html) activeTab = "text";
        if (activeTab === "source" && !m.html) activeTab = "raw";

        const sig = m.id + "|" + activeTab + "|" + activeViewport + "|" + m.size;
        if (!force && sig === lastRenderSig) return;
        lastRenderSig = sig;

        const links = extractLinks(m);
        const hdrEntries = Object.entries(m.headers || {}).sort((a, b) => a[0].localeCompare(b[0]));
        const visibleAtts = (m.attachments || []).map((a, idx) => ({ ...a, idx })).filter((a) => !a.inline || !a.contentId);

        let attHTML = "";
        if (visibleAtts.length) {
          attHTML = '<div class="att-bar">' + visibleAtts.map((a) =>
            '<a class="att-chip" href="/api/message/' + encodeURIComponent(m.id) + '/attachment/' + a.idx + '" download="' + esc(a.filename) + '">' +
              '📎 ' + esc(a.filename) + ' <span style="color:var(--muted)">(' + fmtBytes(a.size) + ')</span>' +
            '</a>'
          ).join("") + '</div>';
        }

        let ccRow = "";
        if (m.cc && m.cc.length) {
          ccRow = '<div class="meta-k">Cc</div><div class="meta-v">' + m.cc.map((a) => '<span class="addr-chip">' + esc(a) + '</span>').join("") + '</div>';
        }

        const tabsHTML =
          (m.html ? '<button class="tab ' + (activeTab === "html" ? "active" : "") + '" data-tab="html">🌐 HTML</button>' : '') +
          '<button class="tab ' + (activeTab === "text" ? "active" : "") + '" data-tab="text">📄 Text</button>' +
          (m.html ? '<button class="tab ' + (activeTab === "source" ? "active" : "") + '" data-tab="source">&lt;/&gt; HTML Source</button>' : '') +
          '<button class="tab ' + (activeTab === "links" ? "active" : "") + '" data-tab="links">🔗 Links <span class="tab-badge">' + links.length + '</span></button>' +
          '<button class="tab ' + (activeTab === "headers" ? "active" : "") + '" data-tab="headers">📋 Headers <span class="tab-badge">' + hdrEntries.length + '</span></button>' +
          '<button class="tab ' + (activeTab === "raw" ? "active" : "") + '" data-tab="raw">🧾 Raw</button>';

        const viewportHTML = activeTab === "html"
          ? '<div class="seg" id="vpSeg">' +
              '<button data-vp="desktop" class="' + (activeViewport === "desktop" ? "active" : "") + '">🖥 Desktop</button>' +
              '<button data-vp="tablet" class="' + (activeViewport === "tablet" ? "active" : "") + '">📱 Tablet</button>' +
              '<button data-vp="mobile" class="' + (activeViewport === "mobile" ? "active" : "") + '">📲 Mobile</button>' +
            '</div>'
          : '';

        let stageContent = "";
        let stageClass = "stage";
        if (activeTab === "html") {
          stageClass = "stage html-stage";
          stageContent =
            '<div class="iframe-shell ' + activeViewport + '">' +
              '<iframe class="email-frame" id="emailFrame" sandbox="allow-popups allow-popups-to-escape-sandbox"></iframe>' +
            '</div>';
        } else if (activeTab === "text") {
          const txt = m.text || m.body || "(No plain text part in this message)";
          stageContent =
            '<div class="text-card">' +
              '<div class="code-head"><span>Decoded Plain Text</span><button class="btn sm secondary" id="btnCopyText">📋 Copy Text</button></div>' +
              '<div class="text-body">' + linkifyText(txt) + '</div>' +
            '</div>';
        } else if (activeTab === "source") {
          stageContent =
            '<div class="code-card">' +
              '<div class="code-head"><span>Decoded HTML Source (' + fmtBytes((m.html || "").length) + ')</span><button class="btn sm secondary" id="btnCopyHtml">📋 Copy HTML</button></div>' +
              '<pre class="code-pre">' + esc(m.html || "") + '</pre>' +
            '</div>';
        } else if (activeTab === "links") {
          stageContent =
            '<div class="table-card">' +
              '<div class="code-head"><span>Extracted Links (' + links.length + ')</span></div>' +
              (links.length
                ? '<div class="link-list">' + links.map((l, i) =>
                    '<div class="link-row">' +
                      '<div class="link-info">' +
                        '<div class="link-label">' + esc(l.label) + '</div>' +
                        '<div class="link-url">' + esc(l.href) + '</div>' +
                      '</div>' +
                      '<div class="link-acts">' +
                        '<a class="btn sm" href="' + esc(l.href) + '" target="_blank" rel="noopener noreferrer">Open ↗</a>' +
                        '<button class="btn sm secondary" data-copy-link="' + i + '">📋 Copy</button>' +
                      '</div>' +
                    '</div>'
                  ).join("") + '</div>'
                : '<div style="color:var(--muted);font-size:13px;padding:12px 0">No links found in this message.</div>') +
            '</div>';
        } else if (activeTab === "headers") {
          stageContent =
            '<div class="table-card">' +
              '<div class="code-head"><span>MIME &amp; SMTP Headers</span></div>' +
              '<table class="kv">' + hdrEntries.map(([k, v]) =>
                '<tr><th>' + esc(k) + '</th><td>' + esc(v) + '</td></tr>'
              ).join("") + '</table>' +
            '</div>';
        } else {
          stageContent =
            '<div class="code-card">' +
              '<div class="code-head"><span>Raw RFC 5322 Message (' + fmtBytes(m.size) + ')</span><button class="btn sm secondary" id="btnCopyRaw">📋 Copy Raw</button></div>' +
              '<pre class="code-pre">' + esc(m.raw || m.body || "") + '</pre>' +
            '</div>';
        }

        el.innerHTML =
          '<div class="msg-hdr">' +
            '<div class="msg-hdr-top">' +
              '<h1 class="msg-hdr-subj">' + esc(m.subject) + '</h1>' +
              '<div class="msg-hdr-actions">' +
                '<a class="btn sm secondary" href="/api/message/' + encodeURIComponent(m.id) + '/download">⬇ .eml</a>' +
                '<button class="btn sm danger" id="btnDelActive">🗑 Delete</button>' +
              '</div>' +
            '</div>' +
            '<div class="meta-grid">' +
              '<div class="meta-k">From</div><div class="meta-v"><span class="addr-chip">' + esc(m.from) + '</span></div>' +
              '<div class="meta-k">To</div><div class="meta-v">' + (m.to || []).map((a) => '<span class="addr-chip">' + esc(a) + '</span>').join("") + '</div>' +
              ccRow +
              '<div class="meta-k">Date</div><div class="meta-v">' + esc(m.date) + ' &middot; ' + fmtBytes(m.size) + '</div>' +
            '</div>' +
            attHTML +
          '</div>' +
          '<div class="view-bar">' +
            '<div class="tabs" id="viewTabs">' + tabsHTML + '</div>' +
            '<div class="view-tools">' + viewportHTML + '</div>' +
          '</div>' +
          '<div class="' + stageClass + '">' + stageContent + '</div>';

        if (activeTab === "html" && m.html) {
          const frame = $("emailFrame");
          if (frame) frame.srcdoc = prepareEmailHTML(m.html);
        }

        const tabsEl = $("viewTabs");
        if (tabsEl) {
          tabsEl.onclick = (e) => {
            const b = e.target.closest("[data-tab]");
            if (b) { activeTab = b.dataset.tab; renderView(true); }
          };
        }
        const vpEl = $("vpSeg");
        if (vpEl) {
          vpEl.onclick = (e) => {
            const b = e.target.closest("[data-vp]");
            if (b) { activeViewport = b.dataset.vp; renderView(true); }
          };
        }
        if ($("btnDelActive")) {
          $("btnDelActive").onclick = () => deleteMsg(m.id);
        }
        if ($("btnCopyText")) $("btnCopyText").onclick = () => copyText(m.text || m.body || "", "plain text");
        if ($("btnCopyHtml")) $("btnCopyHtml").onclick = () => copyText(m.html || "", "HTML source");
        if ($("btnCopyRaw")) $("btnCopyRaw").onclick = () => copyText(m.raw || "", "raw email");
        el.querySelectorAll("[data-copy-link]").forEach((btn) => {
          btn.onclick = () => {
            const item = links[Number(btn.dataset.copyLink)];
            if (item) copyText(item.href, "link URL");
          };
        });
      }

      async function deleteMsgs(ids) {
        if (!ids || !ids.length) return;
        await fetch("/api/delete", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ ids }),
        });
        const drop = new Set(ids);
        for (const id of ids) selectedIds.delete(id);
        if (drop.has(activeId)) {
          activeId = "";
          lastRenderSig = "";
        }
        toast(ids.length === 1 ? "Email deleted" : "Deleted " + ids.length + " emails");
        await load(true);
      }

      async function deleteMsg(id) {
        await deleteMsgs([id]);
      }

      $("msgList").onclick = async (e) => {
        const chk = e.target.closest("[data-chk]");
        if (chk) {
          e.stopPropagation();
          const id = chk.dataset.chk;
          const checked = chk.checked;
          if (e.shiftKey && lastCheckedId) {
            const list = filteredMessages();
            const a = list.findIndex((m) => m.id === lastCheckedId);
            const b = list.findIndex((m) => m.id === id);
            if (a !== -1 && b !== -1) {
              const [lo, hi] = a < b ? [a, b] : [b, a];
              for (let i = lo; i <= hi; i++) {
                if (checked) selectedIds.add(list[i].id);
                else selectedIds.delete(list[i].id);
              }
            }
          } else {
            if (checked) selectedIds.add(id);
            else selectedIds.delete(id);
          }
          lastCheckedId = id;
          lastListSig = "";
          renderList();
          return;
        }
        const del = e.target.closest("[data-del]");
        if (del) {
          e.stopPropagation();
          await deleteMsg(del.dataset.del);
          return;
        }
        const item = e.target.closest("[data-id]");
        if (item) {
          const id = item.dataset.id;
          const m = messages.find((x) => x.id === id);
          activeId = id;
          if (m) activeTab = m.html ? "html" : "text";
          await markRead(id);
          lastListSig = "";
          renderList();
        }
      };

      $("chkSelectAll").onchange = (e) => {
        const list = filteredMessages();
        if (e.target.checked) {
          list.forEach((m) => selectedIds.add(m.id));
        } else {
          list.forEach((m) => selectedIds.delete(m.id));
        }
        lastListSig = "";
        renderList();
      };

      $("btnClearSel").onclick = () => {
        selectedIds.clear();
        lastCheckedId = "";
        lastListSig = "";
        renderList();
      };

      $("btnDelSel").onclick = async () => {
        const ids = Array.from(selectedIds);
        if (!ids.length) return;
        await deleteMsgs(ids);
      };

      $("btnMarkSel").onclick = async () => {
        const ids = Array.from(selectedIds);
        if (!ids.length) return;
        await fetch("/api/mark-read", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ ids }),
        });
        const set = new Set(ids);
        messages.forEach((m) => { if (set.has(m.id)) m.read = true; });
        updateCounts();
        lastListSig = "";
        renderList();
        toast("Marked " + ids.length + " read");
      };

      $("filterPills").onclick = (e) => {
        const b = e.target.closest("[data-filter]");
        if (!b) return;
        activeFilter = b.dataset.filter;
        $("filterPills").querySelectorAll(".fpill").forEach((p) => p.classList.toggle("active", p === b));
        lastListSig = "";
        renderList();
      };

      $("searchBox").oninput = (e) => {
        searchQuery = e.target.value || "";
        lastListSig = "";
        renderList();
      };

      $("btnMarkAll").onclick = async () => {
        await fetch("/api/mark-all-read", { method: "POST" });
        messages.forEach((m) => (m.read = true));
        updateCounts();
        lastListSig = "";
        renderList();
        toast("All emails marked read");
      };

      $("btnTest").onclick = async () => {
        await fetch("/api/send-test", { method: "POST" });
        activeId = "";
        lastRenderSig = "";
        await load(true);
        toast("Test HTML email sent");
      };

      $("btnRefresh").onclick = () => { load(true); toast("Inbox refreshed"); };

      $("btnClear").onclick = async () => {
        if (!messages.length) return;
        await fetch("/api/clear", { method: "POST" });
        selectedIds.clear();
        lastCheckedId = "";
        activeId = "";
        lastRenderSig = "";
        await load(true);
        toast("Inbox cleared");
      };

      $("btnTheme").onclick = () => {
        applyTheme(document.documentElement.dataset.theme === "light" ? "dark" : "light");
      };

      $("smtpBadge").onclick = () => $("smtpModal").classList.add("open");
      $("btnCloseModal").onclick = () => $("smtpModal").classList.remove("open");
      $("smtpModal").onclick = (e) => { if (e.target === $("smtpModal")) $("smtpModal").classList.remove("open"); };
      $("btnCopyEnv").onclick = () => copyText($("smtpEnvCode").textContent, "Laravel .env config");

      load(true);
      setInterval(() => load(false), 3000);
    })();
  </script>
</body>
</html>
`

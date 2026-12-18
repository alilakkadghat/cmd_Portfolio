# `imalibtw.in` — Interactive SSH Terminal Portfolio

An interactive, full-screen TUI portfolio served directly over SSH — built with **Go**, **Charm (`wish` + `bubbletea` + `lipgloss`)**, and pure-Go **SQLite**. Works out-of-the-box on Windows, macOS, and Linux terminals with zero installs.

```bash
ssh sh.imalibtw.in
```

## Features

- **7 Interactive Views** (`1–7`, `←/→`, or click tabs with mouse):
  1. **Overview** — ASCII banner, animated tagline, live IST clock, availability badge, visitor counter, and OSC 8 clickable links.
  2. **Projects** — Split-pane showcase (WhisperDraw, Drishti, CareerOrbit, Spider-Verse 3D, Data Analytics Suite).
  3. **Experience & Research** — Interactive timeline (Samta Foundation, Jaslok Hospital Sanket Setu, MPSTME ACM, Freelance, NadiAI).
  4. **Skills & Live GitHub** — Categorized stack + live `@alilakkadghat` telemetry, 20-week ASCII contribution heatmap, and recent push activity.
  5. **Gemini AI Assistant** — Real-time streaming Q&A + toggleable **Client Project-Fit Advisor** (`Ctrl+F`).
  6. **Hire Me** — Terminal contact form that saves leads to SQLite and fires instant **Discord / Slack / Telegram** alerts.
  7. **Visitor Guestbook** — Live SQLite-backed guestbook visitors can sign.
- **Scannable ASCII QR Modal** (`q`) — Toggle between booking link (`imalibtw.in/hire`) and web portfolio (`imalibtw.in`).
- **4 Switchable Themes** (`t`) — Cyber Cyan, Dracula, Amber CRT, Matrix.
- **Hidden Snake Mini-Game** (`g`) — Playable terminal Snake inside SSH.
- **Zero-Recompile Content Updates** — Edit `data/profile.json` directly and restart.

---

## Quick Start (Local via Docker)

1. Copy the environment template:
   ```bash
   cp .env.example .env
   ```
   *(Optional: add your `GEMINI_API_KEY` and `WEBHOOK_URL` in `.env`.)*

2. Build and start the SSH server:
   ```bash
   docker compose up -d --build
   ```

3. Connect from any terminal (Windows PowerShell, macOS Terminal, Linux):
   ```bash
   ssh -p 2222 localhost
   ```

---

## Deploying to Your VPS (`ssh sh.imalibtw.in`)

1. **Point DNS** in Cloudflare (or your DNS provider):
   - Add an `A` record: `sh` -> `<YOUR_VPS_IP>` (**DNS only / grey cloud**, since Cloudflare proxy only handles HTTP/HTTPS, not SSH).

2. **Free Port 22 on your VPS** *(so visitors don't need `-p 2222`)*:
   - Edit `/etc/ssh/sshd_config` on your VPS and change `Port 22` to `Port 2200` (remember to allow `2200/tcp` in `ufw` first!).
   - Restart sshd: `sudo systemctl restart ssh`
   - Test your admin SSH on port 2200 before closing your current session!

3. **Run the container on Port 22**:
   - Set `HOST_SSH_PORT=22` in `.env` on your VPS.
   - Run:
     ```bash
     docker compose up -d --build
     ```

4. **Test from anywhere**:
   ```bash
   ssh sh.imalibtw.in
   ```

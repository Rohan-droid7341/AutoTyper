# ⌨️ Auto Typer (with Human Error & Jitter)

> **Auto Typer with Human Error** — Turn your mobile phone or tablet into an external typing companion for your **Windows** or **macOS** computer. Simulates natural human typing cadences, adjacent QWERTY key typos, automatic backspace corrections, smart IDE indentation, and smart IDE bracket handling over local Wi-Fi or USB.

---

## ⚡ Highlights & Key Features

- **💻 Cross-Platform (Windows & macOS)**: Native Win32 `SendInput` on Windows and built-in `osascript` + `pbcopy` on macOS (Apple Silicon & Intel).
- **📱 Phone-to-Computer Control**: Type or paste on your phone; watch it type into your active window (VS Code, IntelliJ, browser editors, terminal).
- **🔒 QR Code & PIN Security**: Scanning the QR code on the pairing dashboard grants write permissions. Unpaired devices are blocked from typing.
- **👻 4-Level Human-like Jitter**:
  - `Low (25%)`: Subtle human variance.
  - `Med (50%)`: Natural everyday typing cadence.
  - `High (80%)`: Dynamic acceleration/deceleration between easy and complex characters.
  - `Chaos (120% + Pauses)`: Rapid bursts with cognitive thinking pauses (150–400ms after punctuation like `;`, `.`, `{}` and spaces).
- **🙈 Realistic Oops Mode (QWERTY Adjacent Typos)**:
  - Hits actual neighboring keys on a QWERTY keyboard (e.g. `w`/`r`/`s` instead of `e`).
  - Adjustable typo rate from **1%** (subtle/pro) to **25%** (erratic).
  - 20% chance of double-typos ("fat-finger" two keys, hesitate, double-backspace, and correct).
- **🧠 Smart IDE Auto-Indent**: Automatically detects auto-indentation in editors like VS Code; calculates indentation offsets and dedents with Backspace to preserve indentation.
- **🧩 VS Code / IDE Smart Brackets**: Tracks auto-closed `( )`, `[ ]`, `{ }` outside strings/comments — skips over same-line closing brackets and jumps to IDE-created closing lines on multi-line blocks so you never get extra brackets.
- **📋 Fast Paste Mode**: Instant clipboard injection for large codebases (`CF_UNICODETEXT` on Windows, `pbcopy` + `Cmd+V` on macOS).
- **⏱️ Focus Countdown & Screen Corner Failsafe**: 0–60s customizable countdown before typing starts; moving mouse to any screen corner immediately halts execution.
- **🚀 100% Self-Contained Go Executables**: Zero runtime dependencies (no Python, pip, or Node required).

---

## 🚀 Quick Start

### 🪟 Windows

1. Open `release/AutoTyper-v1.0.0-windows-amd64/`:
   ```
   ├── server.exe           ← Double-click to launch (runs in background, opens Pairing Hub)
   ├── stop.exe             ← Double-click to cleanly shut down
   ├── allow-firewall.bat   ← Run once as Administrator if local Wi-Fi blocks connections
   └── QUICKSTART.txt
   ```
2. Double-click **`server.exe`** — it starts silently and opens `http://localhost:8080/dashboard`.
3. If your phone cannot connect over Wi-Fi, right-click **`allow-firewall.bat`** → **Run as administrator** (one-time setup).

### 🍎 macOS (Apple Silicon & Intel)

1. Choose the folder matching your Mac:
   - **Apple Silicon (M1 / M2 / M3 / M4)**: `release/AutoTyper-macos-arm64/`
   - **Intel Mac**: `release/AutoTyper-macos-amd64/`
2. Open **Terminal** in that folder, make the binaries executable, and launch the server:
   ```bash
   chmod +x server stop
   ./server
   ```
   *(If macOS blocks the binary after downloading from the internet, run `xattr -cr .` first.)*
3. **One-time Accessibility Permission**: When prompted (or before typing), go to **System Settings → Privacy & Security → Accessibility** and enable your **Terminal** app (or `server`) so macOS allows simulated keystrokes.
4. To stop the server later, run `./stop` or click **🛑 Stop Server** on the dashboard.

---

## 📱 How to Use (Windows & macOS)

### 1. Pair Your Phone
- Scan the **QR Code** on the Pairing Hub (`http://localhost:8080/dashboard`) using your phone's camera.
- *Or*: Open the displayed pairing URL on your phone and enter the **6-digit PIN**.

### 2. Configure & Start Typing
1. Paste or type your code into the phone app.
2. Configure speed (10–500 WPM), **Human-like Jitter**, **Oops Mode**, **Smart IDE Auto-Indent**, and **🧩 VS Code / IDE Smart Brackets** (enable when typing into VS Code or IDEs that auto-close brackets).
3. Tap **Start Typing** and click into your target editor during the countdown!

### 3. Stop Anytime
- **Windows**: Double-click `stop.exe`, or click **🛑 Stop Server** on the dashboard.
- **macOS**: Run `./stop` in Terminal, press `Ctrl+C`, or click **🛑 Stop Server** on the dashboard.
- **Emergency Failsafe (Both)**: Move your mouse cursor to any corner of the screen.

---

## 🛠️ Building from Source

Requires [Go 1.22+](https://go.dev):

```bash
# Run unit tests
go test ./...

# Windows (64-bit)
go build -ldflags="-H=windowsgui -s -w" -o server.exe ./cmd/server
go build -ldflags="-s -w" -o stop.exe ./cmd/stop

# macOS (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o server ./cmd/server
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o stop ./cmd/stop

# macOS (Intel)
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o server ./cmd/server
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o stop ./cmd/stop
```

All HTML, CSS, JavaScript, and icons are embedded directly into `server` / `server.exe` using Go's `//go:embed`.

---

## 📄 License
MIT License.

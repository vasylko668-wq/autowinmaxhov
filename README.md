# AutoWinMaxHov



A lightweight, native Windows 11 system-tray utility written in Go that automatically maximizes resizable windows on launch and disables the Windows 11 Snap Layouts hover grid on the Maximize button.



Forked and extended from [rpanchyk/winmax](https://github.com/rpanchyk/winmax).



## Features



- **Auto Full Screen:** Monitors window creation events in real time via Win32 `SetWinEventHook` and automatically maximizes any top-level window that exposes a Maximize button (`WS_MAXIMIZEBOX`), while ignoring dialogs, popups, and fixed-size windows.

- **Disable Hover Grid:** Toggles `EnableSnapAssistFlyout` (`0` / `1`) in the Windows Registry (`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`) to eliminate the Snap Layouts flyout popup when hovering over the Maximize button (takes effect after Explorer restarts or on the next sign-in/reboot).

- **Autostart:** Registers or removes the executable in `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` directly from the system tray.

- **Zero Heavy GUI Dependencies:** Built purely on Win32 API calls (`user32.dll`, `shell32.dll`, `kernel32.dll`) with an embedded multi-resolution icon resource (`rsrc.syso`) and `-ldflags="-H=windowsgui"` so no background console window is spawned.



## System Tray Controls



Click or right-click the **AutoWinMaxHov** icon in the Windows 11 system tray to toggle:



| Option | Behavior |

| :--- | :--- |

| **Auto Full Screen** | Enables or pauses automatic maximization of newly opened windows. |

| **Disable Hover Grid** | Sets `EnableSnapAssistFlyout = 0` when checked (removes the Snap Layouts hover grid on next Explorer reload/reboot) or `1` when unchecked. |

| **Autostart** | Adds or removes `autowinmaxhov.exe` from current-user Windows startup. |

| **Exit** | Unhooks Win32 event listeners, removes the tray icon, and exits cleanly. |



## Quick Start



1. Download the latest `autowinmaxhov.exe` and `config.yml` from [Releases](../../releases) into the same folder.

2. Double-click `autowinmaxhov.exe` to start it silently in the Windows 11 system tray.

3. Click the tray icon and enable **Autostart** if you want it to launch automatically when you sign in.



### Building from Source



```powershell

git clone https://github.com/vasylko668-wq/autowinmaxhov.git

cd autowinmaxhov

go build -ldflags="-H=windowsgui" -o autowinmaxhov.exe ./cmd/winmax

```



To run in console debug mode instead of background tray-only mode:



```powershell

go build -o autowinmaxhov.exe ./cmd/winmax

.\autowinmaxhov.exe foreground

```



## Configuration (`config.yml`)



Keep `autowinmaxhov.exe` and `config.yml` in the same folder. By default, `config.yml` uses an empty rule list so **Auto Full Screen** applies universally to all supported top-level windows:



```yaml

apps: []

```



To restrict auto-maximization to specific applications, populate `apps` with window title or process matching rules:



```yaml

apps:

  - name: "MetaTrader"

    match:

      condition: "OR"

      title: "MetaTrader"

      process: "*terminal*.exe"

```



| Field | Required | Meaning |

| :--- | :--- | :--- |

| `name` | yes | Label used in configuration and logs |

| `match.condition` | no | `AND` (default) or `OR` |

| `match.title` | one of title/process | Window title wildcard pattern |

| `match.process` | one of title/process | Executable path or file name pattern |



`match` may also be written as a list of fields:



```yaml

apps:

  - name: "MetaTrader"

    match:

      - condition: "OR"

      - title: "MetaTrader"

      - process: "*terminal*.exe"

```



## Architecture



```text

autowinmaxhov/

├── cmd/winmax/

│   ├── main.go          # Entry point, foreground/service runner, tray lifecycle

│   └── rsrc.syso        # Embedded Windows .ico resource

├── internal/

│   ├── autostart/       # HKCU\...\Run registry installer/uninstaller

│   ├── config/          # YAML loader and rule validator (supports empty apps: [])

│   ├── daemon/          # SetWinEventHook background event loop

│   ├── hover/           # EnableSnapAssistFlyout registry controller

│   ├── match/           # Process name and window title rule matcher

│   ├── tray/            # Native Win32 Shell_NotifyIconW tray icon and popup menu

│   └── win32/           # Window style inspection (WS_MAXIMIZEBOX, IsTopLevel)

├── app.ico              # Source application icon

└── config.yml           # Runtime configuration

```



## License



[MIT](LICENSE)
# EQL Log Parser

EQL Log Parser is a Windows desktop parser for EverQuest Legends logs. It can follow a live character log or load an archived log, then present session, combat, loot, chat, navigation, and diagnostic views.

The application is built with [Wails](https://wails.io/), Go, React, TypeScript, and SQLite.

## Features

- Live log tailing from the current end of an `eqlog_*.txt` file
- Full archived-log analysis
- Session summaries, experience rate, milestones, and one-click session restarts
- Compact always-on-top overlay with session DPS, experience rate, expandable actor details, and session reset
- Combat encounters with outgoing damage, incoming damage, healing, sources, and timelines
- Searchable, sortable session loot grouped by NPC or item
- Persistent historical loot for manually or heuristically tagged named NPCs
- Group, raid, OOC, shout, and channel chat summaries
- Entity classification for players, pets, NPCs, and named NPCs
- Parser coverage diagnostics and dead-letter inspection
- EverQuest Legends zone navigation and character-planning tools
- Windows installer with desktop and Start Menu shortcuts

## Privacy and data storage

Parsing happens locally. The application does not upload log contents.

Raw lines and parsed events are retained only for the current session or loaded archive. Starting another session clears that transient data. Entity classifications and named-NPC loot history are stored persistently in the user's local application database.

Do not commit or share personal EverQuest log files. Logs can contain character names and private chat messages.

## Installing a release

1. Open the [latest release](https://github.com/lars7899-prog/EQL_log_parser/releases/latest).
2. Under **Assets**, download `EQL-Log-Parser-Family-Setup.exe`.
3. Double-click the installer. Because release builds are currently unsigned, Windows SmartScreen may require **More info** followed by **Run anyway**.
4. The installer places the app in your Windows user profile and automatically creates Desktop and Start Menu shortcuts.
5. Launch **EQL Log Parser**, open **Setup**, select the EverQuest Legends directory and your character, then click **Update Seeds** once.
6. Select the active character log and click **Start Tail**, or select an older log and click **Load Archive**.

For step-by-step help with Setup, live logs, archives, session restarts, entity classifications, and Diagnostics, see the [User Guide](docs/USER_GUIDE.md).

The default game directory is:

```text
C:\Users\Public\Daybreak Game Company\Installed Games\EverQuest Legends
```

## Development

### Requirements

- Windows 10 or 11
- Go 1.25 or newer
- Node.js and npm
- Wails CLI v2
- Microsoft WebView2 Runtime

Install frontend dependencies:

```powershell
cd frontend
npm install
cd ..
```

Run in development mode:

```powershell
wails dev
```

Frontend changes hot-reload. Restart `wails dev` after Go backend changes if the running backend does not refresh.

Run tests:

```powershell
go test ./...
```

Build the production application:

```powershell
wails build
```

Build the self-contained Windows installer:

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\build\package_exe_installer.ps1
```

The installer is written to `build\bin\EQL-Log-Parser-Family-Setup.exe`.

## Project layout

- `app.go` — Wails application API, live-tail lifecycle, and UI-facing summaries
- `internal/parser` — EverQuest log parsing rules and tests
- `internal/db` — SQLite persistence, session queries, classifications, and named loot history
- `frontend` — React and TypeScript user interface
- `data/entities` — NPC and pet seed classifications
- `build` — Wails assets and Windows packaging scripts

## Contributing

Bug reports and parser examples are welcome. When sharing an unrecognized log line, remove private chat content or other personal information first.

Please include tests when adding or changing parser rules.

## License

Licensed under the [MIT License](LICENSE).

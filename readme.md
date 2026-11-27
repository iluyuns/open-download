# OpenDownload

Cross-platform multi-threaded downloader built with [Wails v3](https://wails.io/), Go, and Vue 3. Supports resume, URL replacement resume, and chunk overlap verification.

[中文说明](./readme.zh.md)

## Features

- Multi-threaded downloads (1–32)
- Resume support with SQLite task history
- Replace URL and continue when a link expires
- 64KB overlap check to reduce corrupt merges after URL change
- System tray and download-complete notifications
- Multi-language UI
- Windows / macOS / Linux

## Download

Prebuilt binaries are available on [GitHub Releases](../../releases).

Pick the asset for your OS and run it:

| Platform | Artifact |
|----------|----------|
| Windows | `OpenDownload.exe` |
| macOS | `OpenDownload.app` |
| Linux | `OpenDownload` |

## Build from source

**Requirements**

- Go 1.22+
- Node.js 18+
- [Wails v3 CLI](https://v3.wails.io/)

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

**Develop**

```bash
make dev
# or
wails3 dev
```

**Build**

```bash
make build
# output defaults to bin/
```

## Project layout

```text
.
├── main.go                 # entry, window, tray
├── app.go                  # frontend API
├── wails.yaml              # Wails project config
├── internal/
│   ├── engine/             # multi-thread download & probe
│   ├── model/              # task models
│   ├── storage/            # SQLite persistence
│   └── platform/           # OS-specific helpers
├── frontend/               # Vue 3 UI
└── assets/                 # tray icons, etc.
```

## Acknowledgments

OpenDownload is built on these open-source projects:

| Project | Role | License |
|---------|------|---------|
| [Wails](https://github.com/wailsapp/wails) | Desktop app framework | MIT |
| [Vue](https://github.com/vuejs/core) | Frontend UI | MIT |
| [Vite](https://github.com/vitejs/vite) | Frontend build | MIT |
| [google/uuid](https://github.com/google/uuid) | Task IDs | BSD-3-Clause |
| [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) | Pure Go SQLite | BSD-3-Clause |

Full transitive dependency licenses remain with their upstream packages.

## License

[MIT](./LICENSE)

Copyright (c) 2026 广州市穗野科技有限责任公司

# OpenDownload

跨平台多线程下载器。基于 [Wails v3](https://wails.io/) + Go + Vue 3，支持断点续传、换源续传与分块校验。

[English](./readme.md)

## 功能

- 多线程并发下载（1–32）
- 断点续传，任务历史持久化（SQLite）
- 换源续传：失效链接可粘贴新 URL 继续
- 64KB 重叠字节校验，降低换源合并错文件风险
- 系统托盘、下载完成通知
- 多语言界面
- Windows / macOS / Linux

## 下载

预编译二进制由 CI 自动发布到 [GitHub Releases](../../releases)。

| 平台 | 产物 |
|------|------|
| Windows | `OpenDownload-windows-amd64.exe` |
| macOS | `OpenDownload-macos-arm64.app.zip` |
| Linux | `OpenDownload-linux-amd64.tar.gz` |

发版只需打 tag：

```bash
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions 会构建 Windows / macOS / Linux，并把产物挂到该 tag 的 Release。

## 从源码构建

**依赖**

- Go 1.26+
- Node.js 18+
- [Wails v3 CLI](https://v3.wails.io/)

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@latest
```

**开发**

```bash
make dev
# 或
wails3 dev
```

**打包**

```bash
make build
# 产物默认在 bin/
```

## 工程结构

```text
.
├── main.go                 # 入口、窗口、托盘
├── app.go                  # 前端 API
├── wails.yaml              # Wails 项目配置
├── internal/
│   ├── engine/             # 多线程下载与预检
│   ├── model/              # 任务模型
│   ├── storage/            # SQLite 持久化
│   └── platform/           # 各平台文件定位等
├── frontend/               # Vue 3 UI
└── assets/                 # 托盘图标等
```

## 致谢

OpenDownload 基于以下开源项目：

| 项目 | 用途 | 许可证 |
|------|------|--------|
| [Wails](https://github.com/wailsapp/wails) | 桌面应用框架 | MIT |
| [Vue](https://github.com/vuejs/core) | 前端 UI | MIT |
| [Vite](https://github.com/vitejs/vite) | 前端构建 | MIT |
| [google/uuid](https://github.com/google/uuid) | 任务 ID | BSD-3-Clause |
| [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) | 纯 Go SQLite | BSD-3-Clause |

传递依赖的许可证以各自上游仓库为准。

## 许可证

[MIT](./LICENSE)

Copyright (c) 2026 广州市穗野科技有限责任公司

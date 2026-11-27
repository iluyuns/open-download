package main

import (
	"context"
	"encoding/json"
	"fmt"
	"od/internal/engine"
	"od/internal/model"
	"od/internal/platform"
	"od/internal/storage"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct {
	app         *application.App
	window      application.Window
	ctx         context.Context
	db          *storage.DB
	downloader  *engine.Manager
	configDir   string
	onLocaleSet func(string)
}

type appConfig struct {
	SetupDone        bool   `json:"setup_done"`
	Locale           string `json:"locale,omitempty"`
	NotifyOnComplete bool   `json:"notify_on_complete,omitempty"`
}

func NewApp(app *application.App) *App {
	configDir, _ := os.UserConfigDir()
	configDir = filepath.Join(configDir, "OpenDownload")
	_ = os.MkdirAll(configDir, 0755)
	return &App{app: app, configDir: configDir}
}

func (a *App) setLocaleHook(fn func(string)) {
	a.onLocaleSet = fn
}

func (a *App) setMainWindow(w application.Window) {
	a.window = w
}

func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	a.ctx = ctx

	// 迁移旧目录
	root, _ := os.UserConfigDir()
	oldDir := filepath.Join(root, "OD.app")
	oldDB := filepath.Join(oldDir, "history.db")
	newDB := filepath.Join(a.configDir, "history.db")
	if _, err := os.Stat(newDB); err != nil {
		if _, err2 := os.Stat(oldDB); err2 == nil {
			_ = os.Rename(oldDB, newDB)
		}
	}

	db, err := storage.NewDB(newDB)
	if err != nil {
		return fmt.Errorf("db init failed: %w", err)
	}
	a.db = db
	a.downloader = engine.NewManager(db, func(task *model.DownloadTask) {
		a.app.Event.Emit("task:completed", map[string]string{
			"id":        task.ID,
			"file_name": task.FileName,
		})
	})

	go func() {
		ticker := time.NewTicker(300 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-a.ctx.Done():
				return
			case <-ticker.C:
				tasks, err := a.db.GetAllTasks()
				if err == nil {
					a.downloader.AttachRuntimeStats(tasks)
					a.app.Event.Emit("tasks:update", tasks)
				}
			}
		}
	}()
	return nil
}

func (a *App) ServiceShutdown() error {
	if a.downloader != nil {
		a.downloader.PauseAll()
	}
	if a.db != nil {
		_ = a.db.Close()
	}
	return nil
}

func (a *App) loadConfig() appConfig {
	var cfg appConfig
	b, err := os.ReadFile(filepath.Join(a.configDir, "config.json"))
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(b, &cfg)
	return cfg
}

func (a *App) saveConfig(cfg appConfig) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(a.configDir, "config.json"), b, 0644)
}

// GetLocale 用户语言（配置优先，否则系统）
func (a *App) GetLocale() string {
	if cfg := a.loadConfig(); cfg.Locale != "" {
		return platform.NormalizeLocale(cfg.Locale)
	}
	return platform.LocaleTag()
}

// SetLocale 切换并持久化语言
func (a *App) SetLocale(tag string) string {
	locale := platform.NormalizeLocale(tag)
	cfg := a.loadConfig()
	cfg.Locale = locale
	_ = a.saveConfig(cfg)
	if a.onLocaleSet != nil {
		a.onLocaleSet(locale)
	}
	return locale
}

// ListLocales 可选语言列表
func (a *App) ListLocales() []string {
	return append([]string(nil), platform.SupportedLocales...)
}

// GetNotifyOnComplete 下载完成是否通知（默认关）
func (a *App) GetNotifyOnComplete() bool {
	return a.loadConfig().NotifyOnComplete
}

// SetNotifyOnComplete 开关完成通知
func (a *App) SetNotifyOnComplete(enabled bool) bool {
	cfg := a.loadConfig()
	cfg.NotifyOnComplete = enabled
	_ = a.saveConfig(cfg)
	return cfg.NotifyOnComplete
}

// IsSetupDone 是否完成首次安装引导
func (a *App) IsSetupDone() bool {
	return a.loadConfig().SetupDone
}

// FinishSetup 完成引导并可选创建快捷方式
func (a *App) FinishSetup(desktopShortcut, startMenuShortcut bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if desktopShortcut {
		if err := platform.CreateDesktopShortcut(exe); err != nil {
			return err
		}
	}
	if startMenuShortcut {
		if err := platform.CreateStartMenuShortcut(exe); err != nil {
			return err
		}
	}
	cfg := a.loadConfig()
	cfg.SetupDone = true
	return a.saveConfig(cfg)
}

// CreateShortcuts 手动创建快捷方式
func (a *App) CreateShortcuts(desktopShortcut, startMenuShortcut bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if desktopShortcut {
		if err := platform.CreateDesktopShortcut(exe); err != nil {
			return err
		}
	}
	if startMenuShortcut {
		if err := platform.CreateStartMenuShortcut(exe); err != nil {
			return err
		}
	}
	return nil
}

// HideToTray 隐藏到托盘
func (a *App) HideToTray() {
	if a.window != nil {
		a.window.Hide()
	}
}

// GetDefaultDownloadDir 默认下载目录
func (a *App) GetDefaultDownloadDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "Downloads")
}

// SelectFolder 选择保存目录
func (a *App) SelectFolder() (string, error) {
	return a.app.Dialog.OpenFile().
		SetTitle(platform.FolderDialogTitle(a.GetLocale())).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()
}

// ProbeURL 探测链接
func (a *App) ProbeURL(rawURL string) (*model.ProbeResult, error) {
	return engine.ProbeURL(rawURL)
}

// CreateTask 新建任务并开始
func (a *App) CreateTask(rawURL, saveDir, fileName string, threads int) (*model.DownloadTask, error) {
	probe, err := engine.ProbeURL(rawURL)
	if err != nil {
		return nil, err
	}
	if fileName == "" {
		fileName = probe.FileName
	}
	if saveDir == "" {
		saveDir = a.GetDefaultDownloadDir()
	}
	if threads <= 0 || threads > 32 {
		threads = 8
	}

	task := &model.DownloadTask{
		ID:           uuid.New().String(),
		FileName:     fileName,
		SavePath:     filepath.Join(saveDir, fileName),
		TotalSize:    probe.TotalSize,
		CurrentURL:   rawURL,
		URLHistory:   []string{rawURL},
		ETag:         probe.ETag,
		AcceptRanges: probe.AcceptRanges,
		Status:       model.StatusDownloading,
		ThreadCount:  threads,
		CreatedAt:    time.Now().Unix(),
	}

	task.InitChunks()
	if err := a.db.SaveTask(task); err != nil {
		return nil, err
	}

	go a.downloader.StartTask(task.ID)
	return task, nil
}

// GetTasks 历史任务
func (a *App) GetTasks() ([]*model.DownloadTask, error) {
	tasks, err := a.db.GetAllTasks()
	if err != nil {
		return nil, err
	}
	a.downloader.AttachRuntimeStats(tasks)
	return tasks, nil
}

// PauseTask 暂停
func (a *App) PauseTask(id string) error {
	return a.downloader.PauseTask(id)
}

// ResumeTask 继续
func (a *App) ResumeTask(id string) error {
	go a.downloader.StartTask(id)
	return nil
}

// UpdateURLAndResume 换源续传
func (a *App) UpdateURLAndResume(id string, newURL string, verifyOverlap bool) error {
	task, err := a.db.GetTask(id)
	if err != nil {
		return fmt.Errorf("task not found: %w", err)
	}

	probe, err := engine.ProbeURL(newURL)
	if err != nil {
		return fmt.Errorf("probe failed: %w", err)
	}

	if task.TotalSize > 0 && probe.TotalSize > 0 && task.TotalSize != probe.TotalSize {
		return fmt.Errorf("size mismatch (old: %d, new: %d)", task.TotalSize, probe.TotalSize)
	}

	if verifyOverlap && task.DownloadedSize > 0 {
		if err := engine.VerifyOverlapBytes(task, newURL); err != nil {
			return err
		}
	}

	a.downloader.PauseTask(id)
	task.CurrentURL = newURL
	task.URLHistory = append(task.URLHistory, newURL)
	if probe.ETag != "" {
		task.ETag = probe.ETag
	}
	task.Status = model.StatusDownloading
	task.ErrorMessage = ""

	if err := a.db.SaveTask(task); err != nil {
		return err
	}

	go a.downloader.StartTask(id)
	return nil
}

// DeleteTask 删除任务
func (a *App) DeleteTask(id string, deleteFile bool) error {
	a.downloader.PauseTask(id)
	task, err := a.db.GetTask(id)
	if err == nil && deleteFile {
		_ = os.Remove(task.SavePath)
		_ = os.Remove(task.SavePath + ".odpart")
	}
	return a.db.DeleteTask(id)
}

// RevealInFileManager 定位文件
func (a *App) RevealInFileManager(id string) error {
	task, err := a.db.GetTask(id)
	if err != nil {
		return err
	}
	target := task.SavePath
	if task.Status != model.StatusCompleted {
		if _, err := os.Stat(task.SavePath + ".odpart"); err == nil {
			target = task.SavePath + ".odpart"
		}
	}
	return platform.RevealFile(target)
}

// GetPlatform 当前系统
func (a *App) GetPlatform() string {
	return platform.OSName()
}

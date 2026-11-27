package main

import (
	"embed"
	"log"
	"od/internal/platform"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed assets/tray-light.png
var trayLight []byte

//go:embed assets/tray-dark.png
var trayDark []byte

func main() {
	var window *application.WebviewWindow

	showMain := func() {
		if window == nil {
			return
		}
		window.Show()
		window.UnMinimise()
		window.Restore()
		window.Focus()
		platform.ForceForeground(window.NativeWindow())
	}

	app := application.New(application.Options{
		Name:        "OpenDownload",
		Description: "OpenDownload multi-thread downloader",
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.opendownload.app",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				// 等二号进程退出后再抢焦点更稳
				application.InvokeAsync(func() {
					showMain()
					time.AfterFunc(50*time.Millisecond, func() {
						application.InvokeAsync(showMain)
					})
				})
			},
		},
	})

	svc := NewApp(app)
	app.RegisterService(application.NewService(svc))

	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "OpenDownload",
		Width:            1040,
		Height:           680,
		MinWidth:         880,
		MinHeight:        560,
		Frameless:        runtime.GOOS == "windows",
		BackgroundColour: application.RGBA{Red: 24, Green: 24, Blue: 27, Alpha: 255},
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionNotifications: application.PermissionAllow,
		},
		Mac: application.MacWindow{
			Backdrop: application.MacBackdropTranslucent,
			TitleBar: application.MacTitleBarHiddenInset,
		},
		Windows: application.WindowsWindow{
			Theme:                  application.Dark,
			NonClientRegionSupport: true,
			DisableIcon:            true,
		},
		URL: "/",
	})

	// 关窗进托盘
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		window.Hide()
		e.Cancel()
	})

	// 最小化进托盘
	window.OnWindowEvent(events.Common.WindowMinimise, func(e *application.WindowEvent) {
		window.Hide()
	})

	tray := app.SystemTray.New()
	tray.SetIcon(trayLight)
	tray.SetDarkModeIcon(trayDark)
	tray.SetTooltip("OpenDownload")

	applyTrayMenu := func(locale string) {
		showLabel, quitLabel := platform.TrayLabels(locale)
		menu := app.NewMenu()
		menu.Add("OpenDownload").SetEnabled(false)
		menu.AddSeparator()
		menu.Add(showLabel).OnClick(func(ctx *application.Context) {
			showMain()
		})
		menu.Add(quitLabel).OnClick(func(ctx *application.Context) {
			app.Quit()
		})
		tray.SetMenu(menu)
	}
	applyTrayMenu(svc.GetLocale())
	svc.setLocaleHook(applyTrayMenu)

	tray.OnClick(func() {
		showMain()
	})
	tray.OnDoubleClick(func() {
		showMain()
	})

	svc.setMainWindow(window)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

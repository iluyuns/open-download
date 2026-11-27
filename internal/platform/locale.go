package platform

import "strings"

// 支持的语言
var SupportedLocales = []string{
	"zh", "zh-TW", "en", "ja", "ko",
	"de", "fr", "es", "pt", "ru",
	"vi", "th", "id", "tr", "it",
	"pl", "nl",
}

// NormalizeLocale 归一化语言码
func NormalizeLocale(tag string) string {
	t := strings.ToLower(strings.TrimSpace(tag))
	t = strings.ReplaceAll(t, "_", "-")
	if t == "" {
		return "en"
	}

	// 繁体
	if strings.HasPrefix(t, "zh-hant") ||
		strings.HasPrefix(t, "zh-tw") ||
		strings.HasPrefix(t, "zh-hk") ||
		strings.HasPrefix(t, "zh-mo") {
		return "zh-TW"
	}
	if strings.HasPrefix(t, "zh") {
		return "zh"
	}

	primary := t
	if i := strings.IndexByte(t, '-'); i > 0 {
		primary = t[:i]
	}

	switch primary {
	case "ja", "ko", "de", "fr", "es", "pt", "ru",
		"vi", "th", "id", "tr", "it", "pl", "nl", "en":
		return primary
	default:
		return "en"
	}
}

// TrayLabels 托盘菜单文案
func TrayLabels(locale string) (show, quit string) {
	switch NormalizeLocale(locale) {
	case "zh":
		return "显示主窗口", "退出"
	case "zh-TW":
		return "顯示主視窗", "結束"
	case "ja":
		return "メインウィンドウを表示", "終了"
	case "ko":
		return "메인 창 표시", "종료"
	case "de":
		return "Hauptfenster zeigen", "Beenden"
	case "fr":
		return "Afficher la fenêtre", "Quitter"
	case "es":
		return "Mostrar ventana", "Salir"
	case "pt":
		return "Mostrar janela", "Sair"
	case "ru":
		return "Показать окно", "Выход"
	case "vi":
		return "Hiện cửa sổ chính", "Thoát"
	case "th":
		return "แสดงหน้าต่างหลัก", "ออก"
	case "id":
		return "Tampilkan jendela", "Keluar"
	case "tr":
		return "Ana pencereyi göster", "Çıkış"
	case "it":
		return "Mostra finestra", "Esci"
	case "pl":
		return "Pokaż okno", "Zakończ"
	case "nl":
		return "Hoofdvenster tonen", "Afsluiten"
	default:
		return "Show", "Quit"
	}
}

// FolderDialogTitle 选目录标题
func FolderDialogTitle(locale string) string {
	switch NormalizeLocale(locale) {
	case "zh":
		return "选择保存目录"
	case "zh-TW":
		return "選擇儲存目錄"
	case "ja":
		return "保存フォルダを選択"
	case "ko":
		return "저장 폴더 선택"
	case "de":
		return "Ordner auswählen"
	case "fr":
		return "Choisir un dossier"
	case "es":
		return "Seleccionar carpeta"
	case "pt":
		return "Selecionar pasta"
	case "ru":
		return "Выбрать папку"
	case "vi":
		return "Chọn thư mục"
	case "th":
		return "เลือกโฟลเดอร์"
	case "id":
		return "Pilih folder"
	case "tr":
		return "Klasör seç"
	case "it":
		return "Seleziona cartella"
	case "pl":
		return "Wybierz folder"
	case "nl":
		return "Map kiezen"
	default:
		return "Select folder"
	}
}

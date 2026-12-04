// File: "wallpaper_path.go"

package fyneterm

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Общие для всех платформ операции с файлом обоев: поиск настроек
// рабочего стола отличается от системы к системе, а проверка «это
// существующая картинка поддерживаемого формата» - одна и та же.

// wallpaperExts - расширения картинок, которые умеет декодировать
// пакет (image/png, image/jpeg, image/gif, webp; декодеры
// регистрируются в image.go). SVG и XML-описания
// (desktop-background.xml) не годятся: подложка - готовая картинка.
var wallpaperExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".webp": true,
}

// Внешние операции вынесены в переменные: тесты подменяют их, не
// трогая файловую систему пользователя.
var (
	// existsFile сообщает, есть ли обычный читаемый файл.
	existsFile = func(path string) bool {
		st, err := os.Stat(path)
		return err == nil && st.Mode().IsRegular()
	}
	// homeDir возвращает домашний каталог пользователя.
	homeDir = os.UserHomeDir
)

// wallpaperFile возвращает путь, если это существующий файл картинки
// поддерживаемого формата, иначе "".
func wallpaperFile(path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "~/") {
		home, err := homeDir()
		if err != nil || home == "" {
			return ""
		}
		path = filepath.Join(home, path[2:])
	}
	if !wallpaperExts[strings.ToLower(filepath.Ext(path))] {
		return ""
	}
	if !existsFile(path) {
		return ""
	}
	return path
}

// unquote снимает кавычки GVariant и префикс file:// у URL.
func unquote(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Trim(s, `'"`)
	if strings.HasPrefix(s, "file://") {
		s = strings.TrimPrefix(s, "file://")
	}
	if i := strings.Index(s, "://"); i >= 0 {
		// Прочие схемы (http, smb) локальным файлом не являются.
		return ""
	}
	return s
}

// desktopFileURL превращает значение настройки в путь к файлу: снимает
// кавычки, префикс file:// и процентное кодирование (пробелы в путях
// Plasma кодирует как %20).
func desktopFileURL(value string) string {
	value = strings.Trim(strings.TrimSpace(value), `'"`)
	value = strings.TrimPrefix(value, "file://")
	if strings.Contains(value, "://") {
		return ""
	}
	if !strings.Contains(value, "%") {
		return value
	}
	// Разбор %XX без net/url: путь остаётся путём, а не URL.
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		if value[i] == '%' && i+2 < len(value) {
			if b, err := strconv.ParseUint(value[i+1:i+3], 16, 8); err == nil {
				out.WriteByte(byte(b))
				i += 2
				continue
			}
		}
		out.WriteByte(value[i])
	}
	return out.String()
}

// EOF: "wallpaper_path.go"

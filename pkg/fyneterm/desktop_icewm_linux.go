// File: "desktop_icewm_linux.go"

//go:build linux

package fyneterm

import (
	"path/filepath"
	"strings"
)

// Обои IceWM задаются ключами preferences (и переопределяются
// prefoverride). IceWM популярен на «тонких» сборках Debian, ALT Linux и
// RedOS, где нет файлового менеджера рабочего стола.
const (
	// icewmPreferences - основной файл настроек IceWM.
	icewmPreferences = ".icewm/preferences"
	// icewmPrefOverride - переопределения настроек (читается после).
	icewmPrefOverride = ".icewm/prefoverride"
	// icewmKeyImage - ключ файла обоев.
	icewmKeyImage = "DesktopBackgroundImage"
	// icewmKeyScaled - ключ «растянуть на весь экран».
	icewmKeyScaled = "DesktopBackgroundScaled"
	// icewmKeyCentered - ключ «по центру».
	icewmKeyCentered = "DesktopBackgroundCentered"
	// icewmKeyTiled - ключ «мозаика».
	icewmKeyTiled = "DesktopBackgroundTiled"
	// icewmOn - значение включённой логической настройки IceWM.
	icewmOn = "1"
)

// icewmWallpaper ищет обои IceWM: prefoverride важнее preferences.
func icewmWallpaper() string {
	for _, rel := range []string{icewmPrefOverride, icewmPreferences} {
		if img := wallpaperFile(expandHome(icewmValue(rel, icewmKeyImage))); img != "" {
			return img
		}
	}
	return ""
}

// icewmWallpaperStyle читает способ раскладки: центрирование и мозаика
// задаются отдельными флагами, растяжение - флагом Scaled.
func icewmWallpaperStyle() (DesktopStyle, bool) {
	if icewmValue(icewmPrefOverride, icewmKeyCentered) == icewmOn ||
		icewmValue(icewmPreferences, icewmKeyCentered) == icewmOn {
		return DesktopCentered, true
	}
	if icewmValue(icewmPrefOverride, icewmKeyTiled) == icewmOn ||
		icewmValue(icewmPreferences, icewmKeyTiled) == icewmOn {
		return DesktopTiled, true
	}
	if icewmValue(icewmPrefOverride, icewmKeyScaled) == icewmOn ||
		icewmValue(icewmPreferences, icewmKeyScaled) == icewmOn {
		// IceWM растягивает картинку на весь экран без сохранения
		// пропорций - это DesktopStretched.
		return DesktopStretched, true
	}
	return DesktopZoomed, false
}

// icewmValue читает значение ключа IceWM: строки вида
// DesktopBackgroundImage="/path/w.png" или DesktopBackgroundScaled=1.
func icewmValue(rel, key string) string {
	home, err := homeDir()
	if err != nil || home == "" {
		return ""
	}
	for _, line := range readLines(filepath.Join(home, rel)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, value, ok := splitConfigKey(line)
		if !ok || !strings.EqualFold(k, key) {
			continue
		}
		return strings.Trim(strings.TrimSpace(value), `'"`)
	}
	return ""
}

// EOF: "desktop_icewm_linux.go"

// File: "expandhome.go"

package expandhome

import (
	"fmt"
	"os"
	"path/filepath"
)

// ExpandHome заменяет ведущую тильду файлового пути ~
// на реальный домашний каталог пользователя/сервиса
func ExpandHome(path string) (string, error) {

	// Если путь пустой или не начинается с ~
	// вернуть как есть
	if path == "" || path[0] != '~' {
		return path, nil
	}

	// Обрабатываем случаи: только "~" или "~/"
	if len(path) > 1 && path[1] != '/' && path[1] != '\\' {
		return "", fmt.Errorf(
			"~username syntax is not supported, path must start with ~/ : %s",
			path)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("get home dir fail: %w", err)
	}

	// Отрезаем символ '~' и соединяем с домашним каталогом
	return filepath.Join(home, path[1:]), nil
}

// MustExpandHome заменяет ведущую тильду файлового пути ~
// на реальный домашний каталог пользователя/сервиса.
// В случае ошибки возвращается путь как есть.
func MustExpandHome(path string) string {
	expanded, err := ExpandHome(path)
	if err != nil {
		return path // вернуть как есть
	}
	return expanded
}

// EOF: "expandhome.go"

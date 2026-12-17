// File: "toolpath.go"
// Поиск внешних утилит только в системных каталогах (аудит AUD-CT-04):
// PATH процесса может содержать каталог, доступный на запись другому
// пользователю; подмена утилиты (xclip, fc-match, paplay и т.п.)
// приводила бы к запуску чужого кода.

package fyneterm

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// toolSearchDirs — каталоги поиска внешних утилит (не PATH).
// Переменная, чтобы тесты могли подставить временный каталог.
var toolSearchDirs = func() []string {
	if runtime.GOOS == "windows" {
		return nil
	}
	return []string{"/usr/bin", "/bin", "/usr/local/bin", "/usr/sbin", "/sbin"}
}()

func isExecutable(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0
}

// lookTool находит исполняемый файл name: абсолютный путь проверяется
// напрямую, короткое имя — только в toolSearchDirs.
func lookTool(name string) (string, error) {
	if name == "" {
		return "", exec.ErrNotFound
	}
	if filepath.IsAbs(name) {
		if isExecutable(name) {
			return name, nil
		}
		return "", fmt.Errorf("tool not found: %s", name)
	}
	for _, dir := range toolSearchDirs {
		p := filepath.Join(dir, name)
		if isExecutable(p) {
			return p, nil
		}
	}
	return "", exec.ErrNotFound
}

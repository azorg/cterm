// File: "lookup_linux.go"

//go:build linux

package proc

import (
	"fmt"
	"os"
	"strings"
)

// lookup читает имя и рабочий каталог процесса из /proc (SPEC U3 п.7).
//
// /proc/<pid>/comm - имя программы (одна строка, до 16 знаков);
// /proc/<pid>/cwd - символическая ссылка на рабочий каталог (может быть
// недоступна для чужих/privileged процессов - тогда Dir пуст, а не
// ошибка: имя процесса уже даёт заголовок).
func lookup(pid int) (Info, error) {
	dir := fmt.Sprintf("/proc/%d", pid)
	name, err := os.ReadFile(dir + "/comm")
	if err != nil {
		// Процесс уже завершился (или чужой): сведений нет.
		return Info{}, fmt.Errorf("proc: lookup %d: %w", pid, err)
	}
	info := Info{Name: strings.TrimSpace(string(name))}
	if cwd, err := os.Readlink(dir + "/cwd"); err == nil {
		info.Dir = cwd
	}
	return info, nil
}

// EOF: "lookup_linux.go"

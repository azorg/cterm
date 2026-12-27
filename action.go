// File: "action.go"

package cterm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/azorg/cterm/pkg/confdoc"
	"github.com/azorg/cterm/pkg/expandhome"
	"github.com/azorg/cterm/pkg/genconf"
	"github.com/azorg/cterm/pkg/vt"
	"github.com/azorg/cterm/pkg/yconf"
)

// ErrUsage - ошибка использования командной строки.
var ErrUsage = errors.New("cterm: usage error")

// Action выполняет действия над конфигурацией, заданные опциями
// (--genconf-*, --showconf, --mkconf, --updateconf, --backup,
// --theme-list) и сообщает, нужно ли завершать работу.
//
// Возвращает done=true, если приложение должно выйти (действие
// выполнено).
func (f *Flags) Action(cfg *Config, path string) (done bool, err error) {
	// 1. Печать шаблона конфигурации.
	if genconf.Requested(f.GenConfYML, f.GenConfJSN) {
		format, target, err := genconf.Select(f.GenConfYML, f.GenConfJSN)
		if err != nil {
			return true, err
		}
		return true, emitConfigDocs(format, target, DefaultConfig(),
			genconf.Docs(f.ConfAction.NoComments))
	}
	if f.GenConf {
		format := genconf.FormatYAML
		if yconf.IsJSON(path) {
			format = genconf.FormatJSON
		}
		return true, emitConfigDocs(format, "", DefaultConfig(),
			genconf.Docs(f.ConfAction.NoComments))
	}

	// 2. Печать действующей конфигурации (YAML - с комментариями
	// ключей из документации полей, см. pkg/confdoc).
	if f.ShowConf {
		if yconf.IsJSON(path) {
			return true, yconf.ShowJSON(cfg)
		}
		return true, yconf.ShowYAMLCommented(cfg,
			genconf.Docs(f.ConfAction.NoComments))
	}

	// 3. Список тем.
	if f.ThemeList {
		return true, listThemes(cfg.Theme.Dir)
	}

	// 4. Действия с файлом конфигурации.
	if err := f.ConfAction.Validate(); err != nil {
		return true, err
	}
	if f.ConfAction.Requested() {
		if path == "" {
			return true, fmt.Errorf("%w: --mkconf needs a config path", ErrUsage)
		}
		dir := filepath.Dir(path)
		if err := os.MkdirAll(dir, genconf.DIR_MODE); err != nil {
			return true, fmt.Errorf("cterm: create %q: %w", dir, err)
		}
		if _, err := f.ConfAction.Apply(cfg, path); err != nil {
			return true, err
		}
		if !f.Quiet {
			fmt.Printf("cterm: config %s: %s\n", f.ConfAction.String(), path)
		}
		return true, nil
	}
	return false, nil
}

// SaveConfig записывает конфигурацию в файл, СОХРАНЯЯ комментарии,
// порядок ключей и неизвестные ключи пользователя (yconf.RewriteCommented):
// новые ключи приходят с комментариями из документации полей
// (pkg/confdoc).
//
// Используется окном настроек (SPEC U2 п.9): правка из GUI не должна
// уничтожать оформление файла. Запись атомарная (temp+fsync+rename).
func SaveConfig(path string, cfg *Config) error {
	if path == "" {
		return fmt.Errorf("%w: no config file path", ErrBadConfig)
	}
	if err := cfg.Validate(); err != nil {
		return err
	}
	// Каталог может отсутствовать (чистая система, новый XDG_CONFIG_HOME):
	// yconf пишет атомарно через временный файл рядом, и без каталога
	// сохранение падало с «no such file or directory» (баг 0039).
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("%s: create config dir %q: %w",
				ProgName, dir, err)
		}
	}
	if err := yconf.RewriteCommented(cfg, path, false,
		confdoc.Docs); err != nil {
		return fmt.Errorf("%s: write config %q: %w", ProgName, path, err)
	}
	return nil
}

// emitConfig выводит конфигурацию в формате format в target
// (пустой target - stdout); комментарии ключей - из документации поля
// (confdoc.Docs, поведение по умолчанию).
func emitConfig(format genconf.Format, target string, cfg Config) error {
	return emitConfigDocs(format, target, cfg, confdoc.Docs)
}

// emitConfigDocs - emitConfig с явными комментариями ключей: docs ==
// yconf.NoComments() - без комментариев (--no-comments).
func emitConfigDocs(format genconf.Format, target string, cfg Config,
	docs yconf.DocComments) error {
	path, err := expandhome.ExpandHome(target)
	if err != nil {
		return err
	}
	w, err := genconf.Open(path, true)
	if err != nil {
		return err
	}
	defer func() { _ = w.Close() }()
	return genconf.EmitWith(w, format, cfg, docs)
}

// listThemes печатает встроенные и найденные пользовательские темы.
func listThemes(dir string) error {
	fmt.Println("Built-in themes:")
	for _, name := range vt.BuiltinThemeNames() {
		th, ok := vt.BuiltinTheme(name)
		if !ok {
			continue
		}
		fmt.Printf("  %-12s %s\n", name, th.Description)
	}
	dirs := []string{dir, defaultThemeDir()}
	seen := make(map[string]bool)
	var found int
	for _, d := range dirs {
		if d == "" {
			continue
		}
		entries, err := os.ReadDir(expandHome(d))
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".yaml") {
				continue
			}
			if seen[name] {
				continue
			}
			seen[name] = true
			if found == 0 {
				fmt.Println("Themes from files:")
			}
			found++
			fmt.Printf("  %-12s %s\n",
				strings.TrimSuffix(name, ".yaml"),
				filepath.Join(d, name))
		}
	}
	if found == 0 {
		fmt.Println("No user themes found (put *.yaml into " +
			defaultThemeDir() + ")")
	}
	return nil
}

// EOF: "action.go"

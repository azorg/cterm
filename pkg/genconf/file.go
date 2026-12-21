// File: "file.go"

package genconf

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/azorg/cterm/pkg/confdoc"
	"github.com/azorg/cterm/pkg/yconf"
)

// CONFIG_EXTS - расширения файлов конфигурации в порядке поиска.
var CONFIG_EXTS = []string{".yaml", ".yml", ".json"}

// findConfigFile ищет файл с базовым именем base в каталоге dir,
// перебирая CONFIG_EXTS (возвращает путь и признак находки).
func findConfigFile(dir, base string) (string, bool) {
	for _, ext := range CONFIG_EXTS {
		path := filepath.Join(dir, base+ext)
		if st, err := os.Stat(path); err == nil && !st.IsDir() {
			return path, true
		}
	}
	return "", false
}

// DIR_MODE - права каталога, создаваемого для файла конфигурации.
const DIR_MODE = 0o750

// ErrActionConflicting - одновременно заданы --mkconf и --updateconf.
var ErrActionConflicting = errors.New(
	"genconf: --mkconf and --updateconf are mutually exclusive")

// FileAction - действия с файлом конфигурации, задаваемые опциями
// командной строки:
//
//	--mkconf     - привести файл к текущей конфигурации (Rewrite):
//	               заданные значения заменяются, отсутствующие ключи
//	               добавляются, комментарии YAML, порядок и неизвестные
//	               ключи сохраняются; нет файла - он создаётся;
//	--updateconf - дополнить файл ключами, появившимися в новой версии
//	               (Migrate): заданные значения, комментарии, порядок и
//	               неизвестные ключи не меняются;
//	--backup     - с любым из действий сохранить прежний файл как
//	               <файл>.bak (по умолчанию бэкап не создаётся).
//	--no-comments - с --mkconf/--updateconf (и --genconf*, см.
//	               genconf.Docs) не добавлять комментарии ключей из
//	               документации; комментарии пользователя в файле
//	               остаются (см. yconf.NoComments).
type FileAction struct {
	Make   bool // --mkconf
	Update bool // --updateconf
	Backup bool // --backup

	// NoComments - не добавлять комментарии ключей YAML
	// (--no-comments): при Apply выключает комментарии из Docs.
	NoComments bool

	// Docs - комментарии ключей YAML из документации полей структур
	// (yconf.DocComments). nil - использовать confdoc.Docs (общая
	// таблица, сгенерированная tools/confdocs); пустая не-nil карта -
	// писать без новых комментариев.
	Docs yconf.DocComments
}

// Requested возвращает true, если задано действие над файлом.
func (a FileAction) Requested() bool { return a.Make || a.Update }

// Validate проверяет, что действия не противоречат друг другу.
func (a FileAction) Validate() error {
	if a.Make && a.Update {
		return ErrActionConflicting
	}
	return nil
}

// String возвращает глагол действия для сообщений пользователю
// ("written" либо "updated").
func (a FileAction) String() string {
	if a.Make {
		return "written"
	}
	return "updated"
}

// Apply выполняет действие над файлом path с конфигурацией cfg и
// сообщает, изменилось ли содержимое файла.
//
// cfg - итоговая конфигурация: для --mkconf обычно "дефолты + файл +
// env + CLI", для --updateconf - только значения по умолчанию (в файл
// не должны впечатываться окружение и флаги текущего запуска).
func (a FileAction) Apply(cfg any, path string) (bool, error) {
	if !a.Requested() {
		return false, nil
	}
	if err := a.Validate(); err != nil {
		return false, err
	}
	// Действие CLI не должно писать в стандартный журнал slog (он
	// здесь не настроен): диагностика - в возвращаемой ошибке и в
	// сообщении Write.
	old := slog.Default()
	slog.SetDefault(slog.New(slog.DiscardHandler))
	defer slog.SetDefault(old)

	before, _ := yconf.ReadRegularLimited(path, 4<<20) // файла может не быть
	docs := a.Docs
	if a.NoComments {
		// --no-comments: комментарии не добавляем (новый файл -
		// чистый, новые ключи - без пояснений).
		docs = yconf.NoComments()
	} else if docs == nil {
		// По умолчанию - комментарии из документации структур
		// (pkg/confdoc, генерируется tools/confdocs): новый файл
		// создаётся с пояснениями к ключам, у существующего
		// пользовательские комментарии не меняются.
		docs = confdoc.Docs
	}
	var err error
	if a.Make {
		err = yconf.RewriteCommented(cfg, path, a.Backup, docs)
	} else {
		err = yconf.MigrateCommented(cfg, path, a.Backup, docs)
	}
	if err != nil {
		return false, err
	}
	after, rerr := yconf.ReadRegularLimited(path, 4<<20)
	if rerr != nil {
		return true, nil
	}
	return !bytes.Equal(before, after), nil
}

// Write выполняет действие над файлом path с конфигурацией cfg и
// сообщает результат в w (обычно stderr): "config written/updated:
// PATH" либо "config is up to date: PATH".
func (a FileAction) Write(w io.Writer, cfg any, path string) error {
	changed, err := a.Apply(cfg, path)
	if err != nil {
		return err
	}
	if changed {
		_, err = fmt.Fprintf(w, "config %s: %s\n", a, path)
	} else {
		_, err = fmt.Fprintf(w, "config is up to date: %s\n", path)
	}
	return err
}

// FilePath выбирает файл конфигурации для --mkconf/--updateconf:
//
//   - explicit (заданный -f/-F) - используется как есть; каталог при
//     необходимости создаётся;
//   - иначе первый НАЙДЕННЫЙ файл из dirs (порядок dirs - приоритет);
//   - иначе первый каталог из dirs, доступный для записи, и имя
//     <base>.yaml.
//
// Каталог по умолчанию создаётся с правами DIR_MODE.
func FilePath(explicit, base string, dirs ...string) (string, error) {
	if base == "" {
		return "", errors.New("genconf: empty config base name")
	}
	if explicit != "" {
		dir := filepath.Dir(explicit)
		if err := os.MkdirAll(dir, DIR_MODE); err != nil {
			return "", fmt.Errorf(
				"genconf: create config dir %q: %w", dir, err)
		}
		return explicit, nil
	}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		if path, ok := findConfigFile(dir, base); ok {
			return path, nil
		}
	}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		if writableDir(dir) == nil {
			return filepath.Join(dir, base+".yaml"), nil
		}
	}
	return "", fmt.Errorf(
		"genconf: no writable config directory: %v", dirs)
}

// writableDir создаёт каталог (если нужно) и проверяет, что в нём можно
// создать файл. Проверка нужна, когда каталог существует, но недоступен
// на запись (например, /etc/cterm у непривилегированного пользователя).
func writableDir(dir string) error {
	if err := os.MkdirAll(dir, DIR_MODE); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".genconf-*")
	if err != nil {
		return err
	}
	name := f.Name()
	if cerr := f.Close(); cerr != nil {
		_ = os.Remove(name)
		return cerr
	}
	return os.Remove(name)
}

// EOF: "file.go"

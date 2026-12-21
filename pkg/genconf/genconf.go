// File: "genconf.go"

// Package genconf - общий механизм генерации шаблона конфигурации
// (заготовки) в формате YAML или JSON для приложений/апплетов legacyproject
// и управления существующим файлом конфигурации (--mkconf/--updateconf).
//
// Шаблон печатается на stdout либо сохраняется в файл (опциональный
// аргумент через знак =). Содержимое шаблона - ТОЛЬКО значения
// конфигурации по умолчанию из Go-структуры с yaml/json-тегами. В
// YAML ключи поясняются комментариями из doc-комментариев полей
// (pkg/confdoc, генерируется tools/confdocs); JSON - без
// комментариев (их там не бывает).
//
// FileAction/FilePath - действия над уже существующим файлом:
// --mkconf приводит файл к текущей конфигурации, --updateconf только
// дополняет его новыми ключами; в YAML в обоих случаях сохраняются
// комментарии, порядок и неизвестные ключи (см. pkg/yconf).
//
// По-полевые пояснения генерируются из самих doc-комментариев структур
// (tools/confdocs -> pkg/confdoc), поэтому не дрейфуют
// относительно кода; образцы в doc/config/ остаются для примеров.
package genconf

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/azorg/cterm/pkg/confdoc"
	"github.com/azorg/cterm/pkg/flagoptional"
	"github.com/azorg/cterm/pkg/yconf"
)

// Формат вывода шаблона конфигурации.
type Format int

// Поддерживаемые форматы вывода.
const (
	// FormatYAML - формат YAML (по умолчанию; человекочитаемый).
	FormatYAML Format = iota
	// FormatJSON - формат JSON (без комментариев, для машин).
	FormatJSON
)

// Ошибки генерации шаблона.
var (
	// ErrNoneRequested - ни один genconf-флаг не задан.
	ErrNoneRequested = errors.New("genconf: no format flag given")
	// ErrConflicting - заданы оба взаимоисключающих genconf-флага.
	ErrConflicting = errors.New(
		"genconf: --genconf-yaml and --genconf-json are mutually exclusive")
	// ErrFileExists - целевой файл существует, а --force не задан.
	ErrFileExists = errors.New("genconf: target file exists (use --force)")
	// ErrBadFormat - неподдерживаемый формат вывода.
	ErrBadFormat = errors.New("genconf: unsupported format")
)

// String возвращает каноническое имя формата ("yaml"/"json").
func (f Format) String() string {
	switch f {
	case FormatJSON:
		return "json"
	default:
		return "yaml"
	}
}

// ParseFormat разбирает строку формата ("yaml", "yml", "json").
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "yaml", "yml":
		return FormatYAML, nil
	case "json":
		return FormatJSON, nil
	}
	return FormatYAML, fmt.Errorf("%w: %q", ErrBadFormat, s)
}

// Target - значение опции --genconf-yaml/--genconf-json: необязательный
// путь к файлу, по умолчанию вывод на stdout.
//
// Поддерживается как --genconf-yaml (в stdout), так и
// --genconf-yaml=/путь/файлу (запись в файл). Пустая строка и "-"
// означают stdout.
type Target = flagoptional.Flag

// Requested возвращает true, если задан хотя бы один genconf-флаг.
func Requested(yamlT, jsonT Target) bool {
	return yamlT.Enabled() || jsonT.Enabled()
}

// Select выбирает заданный genconf-флаг и возвращает формат и целевой
// путь. Допустимо задать ровно один из двух флагов; иначе - ошибка.
func Select(yamlT, jsonT Target) (Format, string, error) {
	var n int
	var f Format
	var path string
	if yamlT.Enabled() {
		n++
		f = FormatYAML
		path = yamlT.Value()
	}
	if jsonT.Enabled() {
		n++
		f = FormatJSON
		path = jsonT.Value()
	}
	switch n {
	case 1:
		return f, path, nil
	case 0:
		return FormatYAML, "", ErrNoneRequested
	default:
		return FormatYAML, "", ErrConflicting
	}
}

// nopCloser - обёртка над io.Writer, чей Close ничего не делает
// (используется для os.Stdout при выводе в stdout).
type nopCloser struct{ io.Writer }

// Close ничего не делает (stdout не нужно закрывать).
func (nopCloser) Close() error { return nil }

// Open возвращает writer для цели path. Пустая строка или "-" - stdout
// (Close безопасен). Иначе создаётся файл: если файл уже существует и
// force == false - возвращается ErrFileExists; иначе файл создаётся с
// правами FILE_MODE (0640) с перезаписью.
func Open(path string, force bool) (io.WriteCloser, error) {
	if path == "" || path == "-" {
		return nopCloser{os.Stdout}, nil
	}
	if !force {
		if fi, err := os.Lstat(path); err == nil &&
			(fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular()) {
			return nil, fmt.Errorf("refusing to overwrite non-regular/symlink file: %s", path)
		} else if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		f, err := os.OpenFile(path,
			os.O_CREATE|os.O_WRONLY|os.O_EXCL, yconf.FILE_MODE)
		if errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("%w: %s", ErrFileExists, path)
		}
		return f, err
	}
	// force=true: заменяем атомарно через временный файл в том же
	// каталоге, без раннего O_TRUNC и следования симлинку (аудит AUD-2-10).
	if fi, err := os.Lstat(path); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
			return nil, fmt.Errorf("refusing to overwrite non-regular/symlink file: %s", path)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".genconf-write-*")
	if err != nil {
		return nil, err
	}
	tmpName := tmp.Name()
	w := &atomicFileWriter{f: tmp, tmp: tmpName, dst: path}
	return w, nil
}

// atomicFileWriter пишет во временный файл и заменяет цель при Close
// (атомарно, без следования симлинку). При ошибке временный файл
// удаляется.
type atomicFileWriter struct {
	f      *os.File
	tmp    string
	dst    string
	closed bool
}

// Write пишет данные во временный файл.
func (w *atomicFileWriter) Write(p []byte) (int, error) {
	if w.closed || w.f == nil {
		return 0, os.ErrClosed
	}
	return w.f.Write(p)
}

// Close фиксирует временный файл и переименовывает его в цель.
func (w *atomicFileWriter) Close() error {
	if w.closed {
		return nil
	}
	w.closed = true
	err := w.f.Chmod(yconf.FILE_MODE)
	if err == nil {
		err = w.f.Sync()
	}
	cerr := w.f.Close()
	if err == nil {
		err = cerr
	}
	if err != nil {
		_ = os.Remove(w.tmp)
		return err
	}
	if fi, lerr := os.Lstat(w.dst); lerr == nil {
		if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
			_ = os.Remove(w.tmp)
			return fmt.Errorf("refusing to overwrite non-regular/symlink file: %s", w.dst)
		}
	} else if !os.IsNotExist(lerr) {
		_ = os.Remove(w.tmp)
		return lerr
	}
	if err := os.Rename(w.tmp, w.dst); err != nil {
		_ = os.Remove(w.tmp)
		return err
	}
	return nil
}

// Emit выводит конфигурацию conf в формате f в writer w. Без
// комментариев/шапки - чистые значения по умолчанию (round-trip-safe).
//
// Комментарии ключей - из документации полей (pkg/confdoc);
// явный выбор - EmitWith.
func Emit(w io.Writer, f Format, conf any) error {
	return EmitWith(w, f, conf, confdoc.Docs)
}

// EmitWith - Emit с явными комментариями ключей YAML.
//
// docs == yconf.NoComments() - вывод без комментариев (--no-comments);
// docs == nil - комментарии из документации полей (confdoc.Docs).
// На JSON docs не влияют: комментариев там не бывает.
func EmitWith(w io.Writer, f Format, conf any,
	docs yconf.DocComments) error {

	if docs == nil {
		docs = confdoc.Docs
	}
	switch f {
	case FormatJSON:
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(conf); err != nil {
			return fmt.Errorf("genconf: encode JSON: %w", err)
		}
		return nil
	case FormatYAML:
		data, err := yconf.MarshalYAMLCommented(conf, docs)
		if err != nil {
			return fmt.Errorf("genconf: marshal YAML: %w", err)
		}
		if _, err := w.Write(data); err != nil {
			return fmt.Errorf("genconf: write YAML: %w", err)
		}
		return nil
	default:
		return ErrBadFormat
	}
}

// Docs возвращает комментарии ключей для шаблона (--genconf*) и
// файлов конфигурации (--mkconf/--updateconf): noComments=true -
// yconf.NoComments() (без комментариев, --no-comments), иначе -
// confdoc.Docs (документация полей).
func Docs(noComments bool) yconf.DocComments {
	if noComments {
		return yconf.NoComments()
	}
	return confdoc.Docs
}

// EOF: "genconf.go"

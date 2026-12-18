// File: "yconf.go"

package yconf

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/goccy/go-yaml"
)

// IsYAML возвращает true, если расширение файла
// соответствует шаблону YAML файла.
// Регистр не учитывается.
func IsYAML(fileName string) bool {
	fileName = strings.ToLower(fileName)
	for _, ext := range YAML_EXTS {
		ext = strings.ToLower(ext)
		if len(fileName) >= len(ext) &&
			strings.ToLower(fileName[len(fileName)-len(ext):]) == ext {
			return true
		}
	}
	return false
}

// IsJSON возвращает true, если расширение файла
// соответствует шаблону JSON файла.
// Регистр не учитывается.
func IsJSON(fileName string) bool {
	fileName = strings.ToLower(fileName)
	for _, ext := range JSON_EXTS {
		ext = strings.ToLower(ext)
		if len(fileName) >= len(ext) &&
			strings.ToLower(fileName[len(fileName)-len(ext):]) == ext {
			return true
		}
	}
	return false
}

// Write сохраняет YAML/JSON файл конфигурации.
// Формат выбирается по расширению имени файла.
func Write(conf any, fileName string) error {
	return WriteCommented(conf, fileName, nil)
}

// WriteCommented - Write с комментариями ключей YAML из документации
// Go-структур конфигурации (см. DocComments).
//
// Для JSON docs игнорируются: комментариев в JSON нет.
func WriteCommented(conf any, fileName string, docs DocComments) error {
	return writeFile(conf, fileName, IsJSON(fileName), docs)
}

// WriteYAML сохраняет конфигурацию в YAML независимо от расширения.
func WriteYAML(conf any, fileName string) error {
	return WriteYAMLCommented(conf, fileName, nil)
}

// WriteYAMLCommented - WriteYAML с комментариями ключей из DocComments.
func WriteYAMLCommented(conf any, fileName string,
	docs DocComments) error {

	return writeFile(conf, fileName, false, docs)
}

// WriteJSON сохраняет конфигурацию в JSON независимо от расширения.
func WriteJSON(conf any, fileName string) error {
	return writeFile(conf, fileName, true, nil)
}

// writeFile сохраняет конфигурацию в заданном формате.
//
// Запись атомарная (временный файл в том же каталоге + rename): обрыв
// или ошибка кодирования не оставляют половину конфигурации и не
// затирают прежний файл. Права - FILE_MODE.
//
// В YAML комментарии ключей берутся из docs (в JSON не используются).
func writeFile(conf any, fileName string, asJSON bool,
	docs DocComments) error {

	if fileName == "" {
		err := ErrEmptyFileName
		slog.Error("write config file fail", "err", err)
		return err
	}
	log := slog.With("fileName", fileName)

	var data []byte
	var err error
	if asJSON {
		data, err = json.MarshalIndent(conf, "", "  ")
		if err == nil {
			data = append(data, '\n')
		}
	} else {
		data, err = marshalYAML(conf, docs)
		if err != nil {
			err = fmt.Errorf("encode YAML: %w", err)
		}
	}
	if err != nil {
		log.Error("encode config file fail", "err", err)
		return err
	}
	if err = writeAtomic(fileName, data, FILE_MODE); err != nil {
		log.Error("write config file fail", "err", err)
		return err
	}
	return nil
}

// Read читает YAML/JSON файл конфигурации
func Read(conf any, fileName string) error {
	if fileName == "" {
		err := ErrEmptyFileName
		slog.Error("read config file fail", "err", err)
		return err
	}
	log := slog.With("fileName", fileName)

	if _, err := statRegularConfig(fileName); err != nil {
		log.Debug("open config file fail", "err", err)
		return err
	}
	if IsJSON(fileName) {

		// Открыть файл
		file, err := os.Open(fileName)
		if err != nil {
			log.Debug("open JSON config file fail", "err", err)
			return err
		}

		// Функция закрытия файла перед выходом из процедуры
		// См. Write: своя переменная, иначе ошибка декодирования
		// затиралась и наружу уходил nil (баг 0129).
		closeFile := func() error {
			if cerr := file.Close(); cerr != nil {
				log.Error("close JSON config file fail", "err", cerr)
			}
			return nil
		}

		// Прочитать как JSON
		dec := json.NewDecoder(file)
		if err = dec.Decode(conf); err != nil {
			log.Error("decode JSON config file fail", "err", err)
			_ = closeFile() // ошибка закрытия не перекрывает основную
			return err
		}
		return closeFile()
	}

	// Прочитать как YAML
	data, _, err := readRegularConfig(fileName)
	if err != nil {
		log.Debug("read YAML config file fail", "err", err)
		return err
	}

	if err = decodeYAML(data, conf); err != nil {
		log.Error("unmarshal YAML config file fail", "err", err)
		return err
	}
	return nil
}

// decodeYAML разбирает YAML, превращая панику декодера в ошибку.
//
// goccy/go-yaml паникует (nil-deref) на крафтовых конструкциях при
// разборе в структуру со срезом. Конфигурация - это данные: битый файл
// обязан давать ошибку, а не ронять процесс.
func decodeYAML(data []byte, conf any) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("%w: %v", ErrDecodePanic, r)
		}
	}()
	return yaml.Unmarshal(data, conf)
}

// ShowYAML отображает на stdout конфигурацию в формате YAML
func ShowYAML(conf any) error {
	return ShowYAMLCommented(conf, nil)
}

// ShowYAMLCommented - ShowYAML с комментариями ключей из DocComments.
func ShowYAMLCommented(conf any, docs DocComments) error {
	data, err := marshalYAML(conf, docs)
	if err != nil {
		slog.Error("marshal YAML config fail", "err", err)
		return err
	}
	fmt.Print(string(data))
	return nil
}

// ShowJSON отображает на stdout конфигурацию в формате JSON
func ShowJSON(conf any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(conf); err != nil {
		slog.Error("marshal JSON config and write to stdout fail", "err", err)
		return err
	}
	return nil
}

// EOF: "yconf.go"

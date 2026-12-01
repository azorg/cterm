// File: "const.go"

package yconf

// Права доступа к файлу конфигурации при его создании по умолчанию
const FILE_MODE = 0640

// Известные расширения конфигурационных YAML файлов
var YAML_EXTS = []string{
	".yaml", // рекомендуется
	".yml",  // устаревшее (legacy)
	".yconf",
	".yml.conf",
	".yaml.conf",
}

// Известные расширения конфигурационных JSON файлов
var JSON_EXTS = []string{
	".json", // стандарт
	".jconf",
	".json.conf",
}

// EOF: "const.go"

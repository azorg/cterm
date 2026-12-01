// File: "errors.go"

package yconf

import "errors"

// Ошибки пакета
var (
	// Пустое имя файла
	ErrEmptyFileName = errors.New("empty file name")

	// ErrDecodePanic - декодер YAML упал на входных данных (паника
	// сторонней библиотеки). Ошибка возвращается вызывающему вместо
	// падения процесса.
	ErrDecodePanic = errors.New("yaml decoder panic")

	// errJSONRootNotObject - корень JSON-конфига должен быть объектом.
	errJSONRootNotObject = errors.New("parse JSON: root is not an object")
)

// EOF: "errors.go"

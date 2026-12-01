// File: "flagoptional.go"

package flagoptional

import "flag"

// Flag описывает флаг с необязательным аргументом.
//
//	--flag          -> Enabled() == true, Value() == ""
//	--flag=true     -> Enabled() == true, Value() == "true"
//	--flag=false    -> Enabled() == true, Value() == "false"
//	--flag=VALUE    -> Enabled() == true, Value() == "VALUE"
type Flag struct {
	value string // значение после '='; пусто для формы без значения
	set   bool   // опция присутствовала в командной строке
}

// Проверить, что *Flag соответствует интерфейсу flag.Value.
var _ flag.Value = (*Flag)(nil)

// String возвращает заданное значение (реализует flag.Value).
func (f *Flag) String() string {
	if f == nil {
		return ""
	}
	return f.value
}

// Set сохраняет значение опции без интерпретации (реализует flag.Value).
// Голый --flag попадает сюда как "true", если разбор выполнялся не через
// flagoptional.Parse; Parse нормализует такую форму в пустое значение.
func (f *Flag) Set(str string) error {
	f.value = str
	f.set = true
	return nil
}

// IsBoolFlag сообщает пакету flag, что опцию можно задавать без
// аргумента: --flag. Реализует необязательный интерфейс flag.boolFlag.
func (f *Flag) IsBoolFlag() bool { return true }

// Enabled сообщает, что опция присутствовала в командной строке.
func (f *Flag) Enabled() bool { return f != nil && f.set }

// Value возвращает значение опции буквально. Для незаданной опции и
// формы без аргумента это пустая строка.
func (f *Flag) Value() string {
	if f == nil {
		return ""
	}
	return f.value
}

// EOF: "flagoptional.go"

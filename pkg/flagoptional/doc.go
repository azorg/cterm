// File: "doc.go"

/*
flagoptional описывает флаг с необязательным аргументом.

Тип Flag реализует flag.Value и IsBoolFlag, поэтому регистрируется
через flag.FlagSet.Var. Опция допускает формы:

	--flag          Enabled, Value() == ""
	--flag=true     Enabled, Value() == "true"
	--flag=false    Enabled, Value() == "false"
	--flag=VALUE    Enabled, Value() == "VALUE"

Значение не интерпретируется: Enabled сообщает только о наличии опции
в командной строке, Value возвращает строку буквально.

ВАЖНО: разбирать аргументы нужно через flagoptional.Parse, а не через
fs.Parse. Пакет flag передаёт для голого --flag строку "true", поэтому
без нормализации --flag неотличим от --flag=true. Parse заменяет голые
формы флагов Flag на --flag= (пустое значение) и только затем вызывает
fs.Parse.

Значение может содержать пробелы, если передано одним аргументом:
--flag="some file.json" (кавычки снимает оболочка).

Форма с пробелом (--flag VALUE) не поддерживается: VALUE станет
позиционным аргументом, а --flag будет воспринят как форма без значения.

Типичное применение:

	var out flagoptional.Flag
	fs.Var(&out, "genconf", "generate config [=FILE]")
	flagoptional.Parse(fs, os.Args[1:])
	// out.Enabled() - опция задана; out.Value() == "" - без аргумента.
*/
package flagoptional

// EOF: "doc.go"

// File: "parse.go"

package flagoptional

import (
	"flag"
	"strings"
)

// Parse разбирает args для fs, сохраняя различие между --flag и
// --flag=true. Голые формы флагов Flag заменяются на --flag= (пустое
// значение); без этого пакет flag передаёт для --flag строку "true",
// и форма без значения становится неотличимой от явного --flag=true.
func Parse(fs *flag.FlagSet, args []string) error {
	return fs.Parse(Normalize(fs, args))
}

// Normalize возвращает копию args, в которой голые флаги Flag
// (--flag или -flag) заменены на форму с пустым значением (--flag=).
// Сканирование повторяет разбор flag.FlagSet: оно прекращается на "--"
// или первом позиционном аргументе, а значение не-"булева" флага
// пропускается вместе с флагом.
func Normalize(fs *flag.FlagSet, args []string) []string {
	names := make(map[string]struct{})
	fs.VisitAll(func(f *flag.Flag) {
		if _, ok := f.Value.(*Flag); ok {
			names[f.Name] = struct{}{}
		}
	})
	if len(names) == 0 {
		return args
	}

	out := make([]string, len(args))
	copy(out, args)
	for i := 0; i < len(out); i++ {
		arg := out[i]
		if arg == "--" || arg == "-" || !strings.HasPrefix(arg, "-") {
			break
		}
		name := strings.TrimLeft(arg, "-")
		if name == "" || strings.Contains(name, "=") {
			continue
		}
		if _, ok := names[name]; ok {
			out[i] = arg + "="
			continue
		}
		// Не-Flag: если он не булев, следующий токен - его значение.
		if f := fs.Lookup(name); f != nil && !isBoolFlag(f.Value) {
			i++
		}
	}
	return out
}

// isBoolFlag сообщает, допускает ли значение флаг форму без аргумента.
func isBoolFlag(v flag.Value) bool {
	bf, ok := v.(interface{ IsBoolFlag() bool })
	return ok && bf.IsBoolFlag()
}

// EOF: "parse.go"

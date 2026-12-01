// File: "const.go"

//go:build gui

package main

// helpLineRatio - высота строки руководства к кеглю шрифта: запасной
// вариант, когда MeasureText не дал высоту (пустая строка, тема без
// метрик текста). Используется и при раскладке строк (helpview.go).
const helpLineRatio = 1.4

// EOF: "const.go"

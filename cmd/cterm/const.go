// File: "const.go"

//go:build gui

package main

// helpLineRatio - высота строки руководства к кеглю шрифта: запасной
// вариант, когда MeasureText не дал высоту (пустая строка, тема без
// метрик текста). Используется и при раскладке строк (helpview.go).
const helpLineRatio = 1.4

// appID - идентификатор приложения Fyne (app.NewWithID) и Wayland app_id
// окна (баг 0014). Обязан совпадать с именем пункта меню (cterm.desktop без
// расширения) и StartupWMClass: по app_id lipstick (Aurora) связывает окно с
// .desktop и берёт из него иконку; при пустом id Fyne подставляет
// "missing-id-<время>", и в свотчере рисуется подстановка вместо "$_".
// Проверяется тестом Test_Desktop_AppID.
const appID = "cterm"

// startupInfoEnv - переменная окружения протокола startup notification
// (freedesktop): её выставляет лаунчер, если в .desktop StartupNotify=true.
// По ней cterm сообщает WM о завершении запуска (startup.go).
const startupInfoEnv = "DESKTOP_STARTUP_ID"

// startupInfoChunk - полезная нагрузка одного client message протокола
// _NET_STARTUP_INFO (X11): по спецификации 20 байт на сообщение.
const startupInfoChunk = 20

// EOF: "const.go"

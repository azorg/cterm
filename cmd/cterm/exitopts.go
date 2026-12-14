// File: "exitopts.go"

//go:build gui

package main

import (
	"os"
	"time"

	"fyne.io/fyne/v2"
)

// Настройка завершения по сигналу, общая для всех платформ (gui).
//
// Почему отдельный файл (баг 0032): тип и значение жили в signals.go с
// тегом `gui && !windows`, а пользуется ими main.go (тег `gui`) - в
// наблюдателе потери окна (SPEC U3 п.8, баг 0021). Сборка `-tags gui` под
// Windows падала: `undefined: exitOptionsDefault`, и CI (шаг «windows GUI
// build (mingw)») был красным. Платформозависим остаётся только обработчик
// сигналов: сами сигналы (SIGTERM/SIGHUP/SIGQUIT) на Windows не нужны
// (signals_other.go), а настройка «сохранить состояние и выйти» едина.
//
// Держать здесь: тип exitOptions и значение exitOptionsDefault. Не держать:
// exitSignals, installExitSignals, handleExitSignals - они в signals.go
// (`!windows`) и в signals_other.go (`windows`).

// exitOptions - как реагировать на сигнал: точка выполнения работы в
// главном потоке Fyne, задержка ожидания штатного выхода и аварийный
// выход, если драйвер сигнал не обрабатывает. Отдельная структура нужна,
// чтобы тесты не меняли общие переменные пакета (гонка с уже запущенным
// обработчиком).
type exitOptions struct {
	doAndWait func(func())   // выполнить работу в главном потоке Fyne
	grace     time.Duration  // сколько ждать штатного выхода
	exit      func(code int) // выход, если драйвер сигнал не обработал
}

// exitOptionsDefault - рабочая настройка: главный поток Fyne, секунда
// ожидания, обычный выход процесса.
var exitOptionsDefault = exitOptions{
	doAndWait: fyne.DoAndWait,
	grace:     1 * time.Second,
	exit:      os.Exit,
}

// EOF: "exitopts.go"

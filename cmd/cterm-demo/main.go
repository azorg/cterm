// File: "main.go"

//go:build gui

// cterm-demo - демонстрационное приложение-хозяин (SPEC E, критерий
// приёмки): показывает, как встроить терминал (pkg/fyneterm) и форму
// журнала (pkg/fynelog) в СВОЁ приложение на Fyne.
//
// Терминал работает на PipeSession - без pty и дочернего процесса:
// приложение само "пишет вывод программы" и читает ввод пользователя
// (так же встраивается удалённый сеанс или свой источник).
//
// Запуск: go run -tags gui ./cmd/cterm-demo
package main

import (
	"fmt"
	"log/slog"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/azorg/cterm/pkg/fynelog"
	"github.com/azorg/cterm/pkg/fyneterm"
	"github.com/azorg/cterm/pkg/vt"
)

func main() {
	a := app.New()
	w := a.NewWindow("cterm-demo: терминал и журнал в одном окне")

	// --- левая часть: терминал на канальном сеансе -------------------
	engine, err := vt.New(60, 20)
	if err != nil {
		panic(err)
	}
	sess := fyneterm.NewPipeSession(60, 20)

	term, err := fyneterm.NewTerminal(fyneterm.Config{
		Terminal:   engine,
		Session:    sess,
		Scrollback: 1000,
	})
	if err != nil {
		panic(err)
	}

	// «Программа» в терминале: печатает строки раз в секунду.
	go func() {
		for i := 1; ; i++ {
			sess.Feed([]byte(fmt.Sprintf(
				"\r\x1b[32mdemo\x1b[0m: строка %d, время %s\r\n",
				i, time.Now().Format("15:04:05"))))
			time.Sleep(time.Second)
		}
	}()

	// --- правая часть: форма журнала ---------------------------------
	journal := fynelog.NewJournal(fynelog.Config{Capacity: 1000, Follow: true})

	go func() {
		levels := []slog.Level{
			slog.LevelInfo, slog.LevelDebug,
			slog.LevelWarn, slog.LevelError,
		}
		for i := 1; ; i++ {
			lvl := levels[i%len(levels)]
			journal.Append(fynelog.Entry{
				Time:    time.Now(),
				Level:   lvl,
				Source:  "demo",
				Message: fmt.Sprintf("событие %d", i),
				Fields:  []fynelog.Field{{Key: "i", Value: fmt.Sprint(i)}},
			})
			time.Sleep(700 * time.Millisecond)
		}
	}()

	// --- панель управления -------------------------------------------
	pause := widget.NewButton("Пауза журнала", func() {
		journal.SetPaused(!journal.Paused())
	})
	onlyWarn := widget.NewButton("Только WARN+", func() {
		journal.SetFilter(fynelog.Filter{MinLevel: slog.LevelWarn})
	})
	all := widget.NewButton("Все записи", func() {
		journal.SetFilter(fynelog.Filter{})
	})

	split := container.NewHSplit(
		container.NewMax(term),
		container.NewBorder(
			container.NewHBox(pause, onlyWarn, all), nil, nil, nil,
			journal),
	)
	split.Offset = 0.55

	w.SetContent(split)
	w.Resize(fyne.NewSize(1000, 600))
	w.ShowAndRun()
}

// EOF: "main.go"

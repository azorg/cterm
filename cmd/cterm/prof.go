// File: "prof.go"

//go:build gui

package main

import (
	"os"
	"runtime/pprof"
	"strconv"
	"time"

	"github.com/azorg/cterm/pkg/expandhome"
)

// startCPUProfile включает снятие CPU-профиля по переменным окружения.
//
// Диагностика «cterm тормозит» (баг 0162): замеры без профиля показывают
// только время кадра, а причину видно лишь в профиле. Включается явно и
// не влияет на обычный запуск:
//
//	CTERM_CPUPROFILE=/tmp/cterm.cpu \
//	CTERM_CPUPROFILE_SECS=20 cterm
//	go tool pprof -top /tmp/cterm.cpu
//
// По истечении CTERM_CPUPROFILE_SECS (по умолчанию 15) профиль
// дописывается и процесс завершается - чтобы профиль не «разбавлялся»
// простоем работы с окном.
func startCPUProfile() {
	path := expandhome.MustExpandHome(os.Getenv("CTERM_CPUPROFILE"))
	if path == "" {
		return
	}
	secs, _ := strconv.Atoi(os.Getenv("CTERM_CPUPROFILE_SECS"))
	if secs <= 0 {
		secs = 15
	}
	f, err := os.OpenFile(path,
		os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return
	}
	if err := pprof.StartCPUProfile(f); err != nil {
		_ = f.Close()
		return
	}
	go func() {
		time.Sleep(time.Duration(secs) * time.Second)
		pprof.StopCPUProfile()
		f.Close()
		os.Exit(0)
	}()
}

// EOF: "prof.go"

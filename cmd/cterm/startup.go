// File: "startup.go"

//go:build gui

package main

import "os"

// startupChunk - одна порция сообщения startup notification: полезная
// нагрузка одного client message X11 (startupInfoChunk байт) и признак
// первой порции. Первая уходит как _NET_STARTUP_INFO_BEGIN, остальные -
// как _NET_STARTUP_INFO (протокол libsn).
type startupChunk struct {
	first bool
	data  [startupInfoChunk]byte
}

// startupRemoveMessage собирает сообщение протокола startup notification
// (freedesktop/libsn) о завершении запуска. Формат дословный: libsn
// разбирает пары "поле=значение", разделённые пробелом, а ID берёт до
// первого пробела. Завершающего перевода строки быть НЕ должно: иначе
// "\n" попадает в значение ID, и оконный менеджер не находит
// последовательность (проверено на xfwm4 - курсор "занято" оставался).
func startupRemoveMessage(id string) string {
	return "remove: ID=" + id
}

// startupInfoChunks разбивает сообщение startup notification на порции:
// первая помечена как _NET_STARTUP_INFO_BEGIN, остальные - продолжение.
// Поток сообщения завершается нулём, неполная порция дополняется нулями
// (так же делает libsn, sn_internal_broadcast_xmessage).
func startupInfoChunks(msg string) []startupChunk {
	payload := append([]byte(msg), 0)
	count := (len(payload) + startupInfoChunk - 1) / startupInfoChunk
	chunks := make([]startupChunk, 0, count)
	for rest := payload; len(rest) > 0; {
		chunk := startupChunk{first: len(chunks) == 0}
		n := copy(chunk.data[:], rest)
		chunks = append(chunks, chunk)
		rest = rest[n:]
	}
	return chunks
}

// finishStartupNotification сообщает оконному менеджеру, что окно уже на
// экране: WM снимает курсор "занято", который держит, пока не закрыта
// startup-последовательность, созданная лаунчером (StartupNotify=true в
// .desktop). Без DESKTOP_STARTUP_ID (запуск из терминала) делать нечего.
func finishStartupNotification() {
	id := os.Getenv(startupInfoEnv)
	if id == "" {
		return
	}
	sendStartupInfo(startupInfoChunks(startupRemoveMessage(id)))
}

// EOF: "startup.go"

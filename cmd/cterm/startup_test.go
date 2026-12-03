// File: "startup_test.go"

//go:build gui

package main

import (
	"strings"
	"testing"

	"github.com/azorg/cterm/pkg/testify/require"
)

// Test_Startup_RemoveMessage - сообщение libsn о завершении запуска должно
// быть дословно "remove: ID=<id>" без завершающего перевода строки:
// libsn разбирает пары "поле=значение" и берёт ID до пробела, поэтому
// "\n" попал бы в значение и последовательность не закрылась (баг 0012).
func Test_Startup_RemoveMessage(t *testing.T) {
	id := "cterm-test/cterm/1-0-host_TIME1"
	msg := startupRemoveMessage(id)

	require.Equal(t, "remove: ID="+id, msg)
	require.NotContains(t, msg, "\n", "trailing newline breaks the ID")
}

// Test_Startup_Chunks - разбиение сообщения на client message X11: порции
// по startupInfoChunk байт, поток завершается нулём, хвост порции -
// нулевое дополнение; первая порция - _NET_STARTUP_INFO_BEGIN, остальные -
// продолжение; пустое сообщение тоже даёт одну порцию (нуль).
func Test_Startup_Chunks(t *testing.T) {
	tests := []struct {
		name  string
		msg   string
		count int
	}{
		{name: "empty", msg: "", count: 1},
		{name: "short", msg: "remove: ID=x", count: 1},
		// len(msg)+1 == startupInfoChunk - ровно одна полная порция.
		{name: "exact", msg: strings.Repeat("a", startupInfoChunk-1), count: 1},
		{name: "over", msg: strings.Repeat("a", startupInfoChunk), count: 2},
		{name: "long", msg: startupRemoveMessage(
			"cterm-test/cterm/1-0-host_TIME1"), count: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			chunks := startupInfoChunks(tc.msg)
			require.Equal(t, tc.count, len(chunks))

			var got []byte
			for i, c := range chunks {
				require.Equal(t, i == 0, c.first,
					"only the first chunk is _NET_STARTUP_INFO_BEGIN")
				got = append(got, c.data[:]...)
			}
			require.Equal(t, len(chunks)*startupInfoChunk, len(got),
				"chunks must be full size")

			want := append([]byte(tc.msg), 0)
			require.Equal(t, want, got[:len(want)])
			for _, b := range got[len(want):] {
				require.Equal(t, byte(0), b, "padding must be zero")
			}
		})
	}
}

// EOF: "startup_test.go"

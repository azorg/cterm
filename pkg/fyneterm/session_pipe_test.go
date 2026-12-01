// File: "session_pipe_test.go"

package fyneterm

import (
	"io"
	"testing"
	"time"
)

// TestPipeSessionInput проверяет контракт PipeSession: Feed - вывод
// программы (его читает терминал через Session.Read), Write - ввод
// пользователя (его читает приложение через Input).
//
// До фикса (баг 0048) Write писал в поток вывода: Input() оставался
// пустым, а набранный текст эхо-рисовался терминалом вместо отправки
// приложению.
func TestPipeSessionInput(t *testing.T) {
	s := NewPipeSession(80, 24)
	defer s.Close()

	// Ввод: Write -> Input (приложение видит набранное). Читатель
	// запускается заранее: PipeSession - io.Pipe без буфера, Write
	// ждёт читателя.
	got := make([]byte, 5)
	done := make(chan error, 1)
	go func() {
		_, err := io.ReadFull(s.Input(), got)
		done <- err
	}()
	if _, err := s.Write([]byte("help\r")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Input: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Input did not receive typed bytes")
	}
	if string(got) != "help\r" {
		t.Fatalf("Input = %q, want %q", got, "help\r")
	}

	// Вывод: Feed -> Read (терминал видит вывод программы).
	out := make([]byte, 6)
	go func() {
		_, err := io.ReadFull(s, out)
		done <- err
	}()
	s.Feed([]byte("output"))
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Read: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Read did not receive Feed bytes")
	}
	if string(out) != "output" {
		t.Fatalf("Read = %q, want %q", out, "output")
	}
}

// TestPipeSessionCloseIdempotent - Close не паникует при повторе и
// закрывает обе стороны.
func TestPipeSessionCloseIdempotent(t *testing.T) {
	s := NewPipeSession(10, 5)
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}

// EOF: "session_pipe_test.go"

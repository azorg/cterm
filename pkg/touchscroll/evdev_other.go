// File: "evdev_other.go"

//go:build !linux

package touchscroll

import (
	"context"
	"fmt"
)

// Watch на не-Linux платформах недоступен: двухпальцевый скролл включается
// только на Linux (evdev). Приложение продолжает работать без жеста.
func Watch(ctx context.Context, g *Gesture, fn func(int),
	logf func(string, ...any)) error {

	return fmt.Errorf("touchscroll: только Linux (evdev)")
}

// Devices на не-Linux платформах пуст.
func Devices() []string { return nil }

// EOF: "evdev_other.go"

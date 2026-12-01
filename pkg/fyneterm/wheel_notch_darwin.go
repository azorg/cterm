//go:build darwin

// File: "wheel_notch_darwin.go"

package fyneterm

// WheelNotch - дельта fyne.ScrollEvent.Scrolled на один щелчок колеса на
// macOS: glfw-драйвер Fyne использует здесь scrollSpeed = 10
// (internal/driver/glfw/scroll_speed_darwin.go), ускорения нет. Общий
// комментарий - wheel_notch.go.
const WheelNotch = 10.0

// EOF: "wheel_notch_darwin.go"

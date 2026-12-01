//go:build !darwin

// File: "wheel_notch.go"

package fyneterm

// WheelNotch - дельта fyne.ScrollEvent.Scrolled на ОДИН щелчок колеса:
// glfw-драйвер Fyne умножает одно деление GLFW (1.0) на scrollSpeed = 25
// (internal/driver/glfw/scroll_speed_default.go). На macOS scrollSpeed
// другой - см. wheel_notch_darwin.go; значение сверяется стендом
// harness/wheel-scroll.sh (он падает, если Fyne поменяет единицы).
const WheelNotch = 25.0

// EOF: "wheel_notch.go"

// File: "evdev_size_32.go"

//go:build linux && !(amd64 || arm64 || riscv64 || loong64 || ppc64le || s390x)

package touchscroll

// eventSize — sizeof(struct input_event) на 32-битных платформах
// (ARMv7 планшета Aurora): timeval (2*4) + type(2) + code(2) + value(4) = 16.
const eventSize = 16

// parseEvent разбирает событие: type — смещение 8, code 10, value 12.
func parseEvent(b []byte) Event {
	return Event{
		Type: uint16(b[8]) | uint16(b[9])<<8,
		Code: uint16(b[10]) | uint16(b[11])<<8,
		Value: int32(uint32(b[12]) | uint32(b[13])<<8 |
			uint32(b[14])<<16 | uint32(b[15])<<24),
	}
}

// EOF: "evdev_size_32.go"

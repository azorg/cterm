// File: "evdev_size_64.go"

//go:build linux && (amd64 || arm64 || riscv64 || loong64 || ppc64le || s390x)

package touchscroll

// eventSize — sizeof(struct input_event) на 64-битных платформах:
// struct timeval (2*8) + type(2) + code(2) + value(4) = 24.
const eventSize = 24

// parseEvent разбирает событие: type — смещение 16, code 18, value 20.
func parseEvent(b []byte) Event {
	return Event{
		Type: uint16(b[16]) | uint16(b[17])<<8,
		Code: uint16(b[18]) | uint16(b[19])<<8,
		Value: int32(uint32(b[20]) | uint32(b[21])<<8 |
			uint32(b[22])<<16 | uint32(b[23])<<24),
	}
}

// EOF: "evdev_size_64.go"

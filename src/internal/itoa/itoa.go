// Minimal stub of internal/itoa for TinyGo.
// Must not import strconv/errors/fmt — those depend on reflectlite (cycle).
package itoa

// Itoa converts a signed integer to its decimal string representation.
func Itoa(val int) string {
	if val == 0 {
		return "0"
	}
	neg := val < 0
	if neg {
		val = -val
	}
	var buf [20]byte
	i := len(buf)
	for val > 0 {
		i--
		buf[i] = byte('0' + val%10)
		val /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

package brotli

import "testing"

func FuzzDecode(f *testing.F) {
	f.Add([]byte{0x0b, 0x02, 0x80, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x03})
	f.Add([]byte{0x06})
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeSize(data, 1<<20)
	})
}

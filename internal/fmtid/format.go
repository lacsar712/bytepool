package fmtid

import "strconv"

var buf []byte

// FormatID returns a buffer holding "id=<n>".
func FormatID(id int) []byte {
	buf = buf[:0]
	buf = append(buf, "id="...)
	buf = strconv.AppendInt(buf, int64(id), 10)
	out := make([]byte, len(buf))
	copy(out, buf)
	return out
}

package fmtid_test

import (
	"testing"

	"example.com/bytepool/internal/fmtid"
)

func TestFormatIDSmoke(t *testing.T) {
	got := fmtid.FormatID(7)
	if string(got) != "id=7" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatIDIndependent(t *testing.T) {
	a := fmtid.FormatID(1)
	b := fmtid.FormatID(2)
	if string(a) != "id=1" {
		t.Fatalf("first result overwritten: a=%q b=%q", a, b)
	}
	if string(b) != "id=2" {
		t.Fatalf("second result: %q", b)
	}
}

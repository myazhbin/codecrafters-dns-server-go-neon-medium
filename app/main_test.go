package main

import (
	"bytes"
	"testing"
)

func TestHeaderBytes(t *testing.T) {
	got := handlePacket(nil)
	want := []byte{0x04, 0xd2, 0x80, 0x00, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

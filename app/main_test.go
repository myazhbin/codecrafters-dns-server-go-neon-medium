package main

import (
	"bytes"
	"testing"
)

func TestEncodeName(t *testing.T) {
	got := encodeName("codecrafters.io")
	want := append([]byte("\x0ccodecrafters\x02io"), 0)
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

func TestHandlePacketAnswer(t *testing.T) {
	got := handlePacket(nil)
	name := []byte{12, 'c', 'o', 'd', 'e', 'c', 'r', 'a', 'f', 't', 'e', 'r', 's', 2, 'i', 'o', 0}
	var want []byte
	want = append(want, 0x04, 0xd2, 0x80, 0x00, 0, 1, 0, 1, 0, 0, 0, 0)
	want = append(want, name...)
	want = append(want, 0, 1, 0, 1)
	want = append(want, name...)
	want = append(want, 0, 1, 0, 1, 0, 0, 0, 60, 0, 4, 8, 8, 8, 8)
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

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

func TestHandlePacketQuestion(t *testing.T) {
	got := handlePacket(nil)
	want := []byte{
		0x04, 0xd2, 0x80, 0x00, 0, 1, 0, 0, 0, 0, 0, 0,
		12, 'c', 'o', 'd', 'e', 'c', 'r', 'a', 'f', 't', 'e', 'r', 's',
		2, 'i', 'o', 0,
		0, 1, 0, 1,
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got %x, want %x", got, want)
	}
}

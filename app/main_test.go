package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"net"
	"testing"
)

func TestEncodeDecodeName(t *testing.T) {
	enc := encodeName("codecrafters.io")
	want := append([]byte("\x0ccodecrafters\x02io"), 0)
	if !bytes.Equal(enc, want) {
		t.Fatalf("encode: got %x, want %x", enc, want)
	}
	got, next := decodeName(enc, 0)
	if got != "codecrafters.io" || next != len(enc) {
		t.Fatalf("decode: got (%q, %d), want (%q, %d)", got, next, "codecrafters.io", len(enc))
	}
}

func TestParseAndRespondQuestion(t *testing.T) {
	req := Message{
		Header:    Header{ID: 0x1234, Flags: 0x0100},
		Questions: []Question{{Name: "example.com", Type: 1, Class: 1}},
	}.Bytes()
	resp := handlePacket(req, "")

	h := parseHeader(resp)
	if h.ID != 0x1234 || h.Flags != 0x8100 || h.QDCount != 1 || h.ANCount != 1 {
		t.Fatalf("unexpected header: %+v", h)
	}
	qs, off := parseQuestions(resp, h.QDCount)
	if len(qs) != 1 || qs[0].Name != "example.com" || qs[0].Type != 1 || qs[0].Class != 1 {
		t.Fatalf("unexpected questions: %+v", qs)
	}
	ans := parseAnswers(resp, off, h.ANCount)
	if len(ans) != 1 || ans[0].Name != "example.com" || !bytes.Equal(ans[0].Data, []byte{8, 8, 8, 8}) {
		t.Fatalf("unexpected answers: %+v", ans)
	}
}

func TestResponseFlagsOpcode(t *testing.T) {
	if got := responseFlags(2 << 11); got != 0x9004 {
		t.Fatalf("got %04x, want 9004", got)
	}
}

func TestParseCompressedPacket(t *testing.T) {
	req, err := hex.DecodeString("1e7c0100000200000000000003616263116c6f6e67617373646f6d61696e6e616d6503636f6d000001000103646566c01000010001")
	if err != nil {
		t.Fatal(err)
	}
	resp := handlePacket(req, "")
	h := parseHeader(resp)
	if h.ID != 0x1e7c || h.QDCount != 2 || h.ANCount != 2 {
		t.Fatalf("unexpected header: %+v", h)
	}
	qs, _ := parseQuestions(resp, h.QDCount)
	if len(qs) != 2 || qs[0].Name != "abc.longassdomainname.com" || qs[1].Name != "def.longassdomainname.com" {
		t.Fatalf("unexpected questions: %+v", qs)
	}
}

func TestForwardingServer(t *testing.T) {
	// Mock upstream resolver that only accepts 1 question and returns compressed answer names.
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()

	records := map[string][]byte{
		"abc.longassdomainname.com": {1, 2, 3, 4},
		"def.longassdomainname.com": {5, 6, 7, 8},
	}
	go func() {
		buf := make([]byte, 512)
		for {
			n, addr, err := pc.ReadFrom(buf)
			if err != nil {
				return
			}
			h := parseHeader(buf[:n])
			qs, _ := parseQuestions(buf[:n], h.QDCount)
			if len(qs) != 1 {
				continue // simulate resolver ignoring multi-question packets
			}
			ip := records[qs[0].Name]
			resp := Message{
				Header:    Header{ID: h.ID, Flags: responseFlags(h.Flags), ANCount: 1},
				Questions: qs,
			}.Bytes()
			// Patch ANCount=1 and append compressed answer pointing to offset 12 (0xc00c)
			binary.BigEndian.PutUint16(resp[6:8], 1)
			resp = append(resp, 0xc0, 0x0c, 0, 1, 0, 1, 0, 0, 0, 42, 0, 4)
			resp = append(resp, ip...)
			_, _ = pc.WriteTo(resp, addr)
		}
	}()

	req, _ := hex.DecodeString("1e7c0100000200000000000003616263116c6f6e67617373646f6d61696e6e616d6503636f6d000001000103646566c01000010001")
	resp := handlePacket(req, pc.LocalAddr().String())
	h := parseHeader(resp)
	if h.ID != 0x1e7c || h.QDCount != 2 || h.ANCount != 2 {
		t.Fatalf("unexpected header: %+v", h)
	}
	_, off := parseQuestions(resp, h.QDCount)
	ans := parseAnswers(resp, off, h.ANCount)
	if len(ans) != 2 ||
		ans[0].Name != "abc.longassdomainname.com" || !bytes.Equal(ans[0].Data, []byte{1, 2, 3, 4}) || ans[0].TTL != 42 ||
		ans[1].Name != "def.longassdomainname.com" || !bytes.Equal(ans[1].Data, []byte{5, 6, 7, 8}) || ans[1].TTL != 42 {
		t.Fatalf("unexpected answers: %+v", ans)
	}
}

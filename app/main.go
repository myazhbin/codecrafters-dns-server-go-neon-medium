package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"net"
	"strings"
	"time"
)

type Header struct {
	ID, Flags, QDCount, ANCount, NSCount, ARCount uint16
}

func parseHeader(b []byte) Header {
	return Header{
		ID:      binary.BigEndian.Uint16(b[0:2]),
		Flags:   binary.BigEndian.Uint16(b[2:4]),
		QDCount: binary.BigEndian.Uint16(b[4:6]),
		ANCount: binary.BigEndian.Uint16(b[6:8]),
		NSCount: binary.BigEndian.Uint16(b[8:10]),
		ARCount: binary.BigEndian.Uint16(b[10:12]),
	}
}

func (h Header) Bytes() []byte {
	b := make([]byte, 12)
	binary.BigEndian.PutUint16(b[0:2], h.ID)
	binary.BigEndian.PutUint16(b[2:4], h.Flags)
	binary.BigEndian.PutUint16(b[4:6], h.QDCount)
	binary.BigEndian.PutUint16(b[6:8], h.ANCount)
	binary.BigEndian.PutUint16(b[8:10], h.NSCount)
	binary.BigEndian.PutUint16(b[10:12], h.ARCount)
	return b
}

func encodeName(name string) []byte {
	var b []byte
	for _, label := range strings.Split(name, ".") {
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	return append(b, 0)
}

func decodeName(pkt []byte, off int) (string, int) {
	var labels []string
	next, jumped := 0, false
	for steps := 0; off < len(pkt) && steps < len(pkt); steps++ {
		b := pkt[off]
		if b == 0 {
			if !jumped {
				next = off + 1
			}
			break
		}
		if b&0xc0 == 0xc0 {
			if off+1 >= len(pkt) {
				break
			}
			if !jumped {
				next = off + 2
				jumped = true
			}
			off = int(binary.BigEndian.Uint16(pkt[off:off+2]) & 0x3fff)
			continue
		}
		off++
		if off+int(b) > len(pkt) {
			break
		}
		labels = append(labels, string(pkt[off:off+int(b)]))
		off += int(b)
	}
	if !jumped && next == 0 {
		next = off
	}
	return strings.Join(labels, "."), next
}

type Question struct {
	Name        string
	Type, Class uint16
}

func (q Question) Bytes() []byte {
	b := encodeName(q.Name)
	return binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(b, q.Type), q.Class)
}

func parseQuestions(pkt []byte, count uint16) ([]Question, int) {
	off := 12
	qs := make([]Question, 0, count)
	for range count {
		name, next := decodeName(pkt, off)
		if next+4 > len(pkt) {
			break
		}
		qs = append(qs, Question{
			Name:  name,
			Type:  binary.BigEndian.Uint16(pkt[next : next+2]),
			Class: binary.BigEndian.Uint16(pkt[next+2 : next+4]),
		})
		off = next + 4
	}
	return qs, off
}

type Answer struct {
	Name        string
	Type, Class uint16
	TTL         uint32
	Data        []byte
}

func (a Answer) Bytes() []byte {
	b := encodeName(a.Name)
	b = binary.BigEndian.AppendUint16(b, a.Type)
	b = binary.BigEndian.AppendUint16(b, a.Class)
	b = binary.BigEndian.AppendUint32(b, a.TTL)
	b = binary.BigEndian.AppendUint16(b, uint16(len(a.Data)))
	return append(b, a.Data...)
}

func parseAnswers(pkt []byte, off int, count uint16) []Answer {
	ans := make([]Answer, 0, count)
	for range count {
		name, next := decodeName(pkt, off)
		if next+10 > len(pkt) {
			break
		}
		rdLen := int(binary.BigEndian.Uint16(pkt[next+8 : next+10]))
		if next+10+rdLen > len(pkt) {
			break
		}
		ans = append(ans, Answer{
			Name:  name,
			Type:  binary.BigEndian.Uint16(pkt[next : next+2]),
			Class: binary.BigEndian.Uint16(pkt[next+2 : next+4]),
			TTL:   binary.BigEndian.Uint32(pkt[next+4 : next+8]),
			Data:  append([]byte(nil), pkt[next+10:next+10+rdLen]...),
		})
		off = next + 10 + rdLen
	}
	return ans
}

type Message struct {
	Header    Header
	Questions []Question
	Answers   []Answer
}

func (m Message) Bytes() []byte {
	m.Header.QDCount = uint16(len(m.Questions))
	m.Header.ANCount = uint16(len(m.Answers))
	b := m.Header.Bytes()
	for _, q := range m.Questions {
		b = append(b, q.Bytes()...)
	}
	for _, a := range m.Answers {
		b = append(b, a.Bytes()...)
	}
	return b
}

func responseFlags(reqFlags uint16) uint16 {
	flags := uint16(1<<15) | (reqFlags & 0x7900)
	if reqFlags&0x7800 != 0 {
		flags |= 4
	}
	return flags
}

func forward(resolver string, h Header, q Question) []Answer {
	conn, err := net.DialTimeout("udp", resolver, 2*time.Second)
	if err != nil {
		return nil
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
	query := Message{Header: Header{ID: h.ID, Flags: h.Flags}, Questions: []Question{q}}.Bytes()
	if _, err := conn.Write(query); err != nil {
		return nil
	}
	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	if err != nil || n < 12 {
		return nil
	}
	rh := parseHeader(buf[:n])
	_, off := parseQuestions(buf[:n], rh.QDCount)
	return parseAnswers(buf[:n], off, rh.ANCount)
}

func handlePacket(req []byte, resolver string) []byte {
	if len(req) < 12 {
		return nil
	}
	h := parseHeader(req)
	qs, _ := parseQuestions(req, h.QDCount)
	var ans []Answer
	for _, q := range qs {
		if resolver != "" {
			ans = append(ans, forward(resolver, h, q)...)
		} else {
			ans = append(ans, Answer{Name: q.Name, Type: 1, Class: 1, TTL: 60, Data: []byte{8, 8, 8, 8}})
		}
	}
	return Message{
		Header:    Header{ID: h.ID, Flags: responseFlags(h.Flags)},
		Questions: qs,
		Answers:   ans,
	}.Bytes()
}

func main() {
	resolver := flag.String("resolver", "", "upstream DNS resolver address")
	flag.Parse()

	addr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		panic(err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	buf := make([]byte, 512)
	for {
		n, src, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("read error:", err)
			continue
		}
		if resp := handlePacket(buf[:n], *resolver); resp != nil {
			if _, err := conn.WriteToUDP(resp, src); err != nil {
				fmt.Println("write error:", err)
			}
		}
	}
}

package main

import (
	"encoding/binary"
	"fmt"
	"net"
	"strings"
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

type Question struct {
	Name        string
	Type, Class uint16
}

func (q Question) Bytes() []byte {
	b := encodeName(q.Name)
	return binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(b, q.Type), q.Class)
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

func handlePacket(req []byte) []byte {
	if len(req) < 12 {
		return nil
	}
	h := parseHeader(req)
	return Message{
		Header:    Header{ID: h.ID, Flags: responseFlags(h.Flags)},
		Questions: []Question{{Name: "codecrafters.io", Type: 1, Class: 1}},
		Answers:   []Answer{{Name: "codecrafters.io", Type: 1, Class: 1, TTL: 60, Data: []byte{8, 8, 8, 8}}},
	}.Bytes()
}

func main() {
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
		if resp := handlePacket(buf[:n]); resp != nil {
			if _, err := conn.WriteToUDP(resp, src); err != nil {
				fmt.Println("write error:", err)
			}
		}
	}
}

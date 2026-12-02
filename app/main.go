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

type Message struct {
	Header    Header
	Questions []Question
}

func (m Message) Bytes() []byte {
	m.Header.QDCount = uint16(len(m.Questions))
	b := m.Header.Bytes()
	for _, q := range m.Questions {
		b = append(b, q.Bytes()...)
	}
	return b
}

func handlePacket(_ []byte) []byte {
	return Message{
		Header:    Header{ID: 1234, Flags: 1 << 15},
		Questions: []Question{{Name: "codecrafters.io", Type: 1, Class: 1}},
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
		if _, err := conn.WriteToUDP(handlePacket(buf[:n]), src); err != nil {
			fmt.Println("write error:", err)
		}
	}
}

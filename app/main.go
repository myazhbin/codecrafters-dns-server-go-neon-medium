package main

import (
	"encoding/binary"
	"fmt"
	"net"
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

func handlePacket(_ []byte) []byte {
	return Header{ID: 1234, Flags: 1 << 15}.Bytes()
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

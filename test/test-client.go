package main

import (
	"encoding/binary"
	"fmt"
	"net"
)

func main() {
	serverAddr, err := net.ResolveUDPAddr(
		"udp4",
		"127.0.0.1:3478",
	)
	if err != nil {
		panic(err)
	}

	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	buffer := make([]byte, 1500)

	// ---------------- BINDING REQUEST ----------------

	bindingRequest := make([]byte, 20)

	binary.BigEndian.PutUint16(bindingRequest[0:2], 0x0001)
	binary.BigEndian.PutUint16(bindingRequest[2:4], 0)
	binary.BigEndian.PutUint32(bindingRequest[4:8], 0x2112A442)

	// Binding Transaction ID
	for i := 8; i < 20; i++ {
		bindingRequest[i] = byte(i)
	}

	_, err = conn.WriteToUDP(bindingRequest, serverAddr)
	if err != nil {
		panic(err)
	}

	fmt.Println("Binding Request sent!")

	n, addr, err := conn.ReadFromUDP(buffer)
	if err != nil {
		panic(err)
	}

	fmt.Printf(
		"Received Binding Response: %d bytes from %s\n",
		n,
		addr,
	)

	// ---------------- ALLOCATE REQUEST ----------------

	allocateRequest := make([]byte, 20)

	binary.BigEndian.PutUint16(allocateRequest[0:2], 0x0003)
	binary.BigEndian.PutUint16(allocateRequest[2:4], 0)
	binary.BigEndian.PutUint32(allocateRequest[4:8], 0x2112A442)

	// Different Transaction ID for Allocate
	for i := 8; i < 20; i++ {
		allocateRequest[i] = byte(i + 20)
	}

	_, err = conn.WriteToUDP(allocateRequest, serverAddr)
	if err != nil {
		panic(err)
	}

	fmt.Println("Allocate Request sent!")

	n, addr, err = conn.ReadFromUDP(buffer)
	if err != nil {
		panic(err)
	}

	fmt.Printf(
		"Received Allocate Response: %d bytes from %s\n",
		n,
		addr,
	)

	if n >= 32 {
		attributeType := binary.BigEndian.Uint16(buffer[20:22])
		attributeLength := binary.BigEndian.Uint16(buffer[22:24])

		fmt.Printf("Attribute Type: 0x%04x\n", attributeType)
		fmt.Printf("Attribute Length: %d\n", attributeLength)

		if attributeType == 0x0016 && attributeLength == 8 {
			xorPort := binary.BigEndian.Uint16(buffer[26:28])
			xorIP := binary.BigEndian.Uint32(buffer[28:32])

			port := xorPort ^ uint16(0x2112A442>>16)
			ipValue := xorIP ^ uint32(0x2112A442)

			ip := net.IPv4(
				byte(ipValue>>24),
				byte(ipValue>>16),
				byte(ipValue>>8),
				byte(ipValue),
			)

			fmt.Println("Relay Address:", ip, port)
		}
	}
}

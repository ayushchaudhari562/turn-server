package turn

import (
	"encoding/binary"
	"net"
	"fmt"
)

type Allocation struct {

	ClientAddr *net.UDPAddr
	RelayConn *net.UDPConn
	RelayAddr *net.UDPAddr
}
func CreateAllocation(clientAddr *net.UDPAddr) (*Allocation, error) {
	addr, err := net.ResolveUDPAddr(
		"udp4",
		":0",
	)

	if err != nil {
		return nil, err
	}
	relayConn, err := net.ListenUDP(
		"udp4",
		addr,
	)
	if err != nil {
		return nil, err
	}
	relayAddr := relayConn.LocalAddr().(*net.UDPAddr)

	fmt.Println("Relay created at:", relayAddr)
	// return &Allocation{
	// 	ClientAddr: clientAddr,
	// 	RelayConn:  relayConn,
	// 	RelayAddr:  relayAddr,
	// }, nil

	allocation := &Allocation{
		ClientAddr: clientAddr,
		RelayConn:  relayConn,
		RelayAddr:  relayAddr,
	}
	go func() {
		buffer := make([]byte, 1500)

		for {
			n, addr, err := allocation.RelayConn.ReadFromUDP(buffer)
			if err != nil {
				fmt.Println("Relay read error:", err)
				return
			}

			fmt.Printf(
				"Relay received %d bytes from %s\n",
				n,
				addr,
			)
		}
	}()
	return allocation,nil;
} 

// go func() {
// 	buffer := make([]byte, 1500)

// 	for {
// 		n, addr, err := allocation.RelayConn.ReadFromUDP(buffer)
// 		if err != nil {
// 			fmt.Println("Relay read error:", err)
// 			return
// 		}

// 		fmt.Printf(
// 			"Relay received %d bytes from %s\n",
// 			n,
// 			addr,
// 		)
// 	}
// }()


func CreateAllocateResponse(
	transactionID [12]byte,
	relayAddr *net.UDPAddr,
) []byte {

	ip := relayAddr.IP.To4()
	if ip == nil {
		return nil
	}

	ipValue := binary.BigEndian.Uint32(ip)
	xorIP := ipValue ^ uint32(0x2112A442)
	xorPort := uint16(relayAddr.Port) ^ uint16(0x2112)

	attribute := make([]byte, 12)

	binary.BigEndian.PutUint16(attribute[0:2], 0x0016)
	binary.BigEndian.PutUint16(attribute[2:4], 8)
	attribute[4] = 0
	attribute[5] = 0x01

	binary.BigEndian.PutUint16(attribute[6:8], xorPort)
	binary.BigEndian.PutUint32(attribute[8:12], xorIP)

	packet := make([]byte, 32)

	binary.BigEndian.PutUint16(packet[0:2], 0x0103)
	binary.BigEndian.PutUint16(packet[2:4], 12)
	binary.BigEndian.PutUint32(packet[4:8], 0x2112A442)

	copy(packet[8:20], transactionID[:])
	copy(packet[20:32], attribute)

	return packet
}
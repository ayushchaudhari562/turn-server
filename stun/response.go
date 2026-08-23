package stun

import (
	"encoding/binary"
	"net"
)

const BindingResponse uint16 = 0x0101
const XORMappedAddress uint16 = 0x0020

func CreateBindingResponse(
	transactionID [12]byte,
	clientAddr *net.UDPAddr,
) []byte {

	ip := clientAddr.IP.To4()

	if ip == nil {
		return nil
	}
	ipValue := binary.BigEndian.Uint32(ip)
	xorIP := ipValue ^ MagicCookie
	xorPort := uint16(clientAddr.Port) ^ uint16(MagicCookie>>16)

	packet := make([]byte, 32)

	binary.BigEndian.PutUint16(packet[0:2], BindingResponse)
	binary.BigEndian.PutUint16(packet[2:4], 12)
	binary.BigEndian.PutUint32(packet[4:8], MagicCookie)
	copy(packet[8:20], transactionID[:])

	binary.BigEndian.PutUint16(packet[20:22], XORMappedAddress)
	binary.BigEndian.PutUint16(packet[22:24], 8)
	packet[24] = 0
	packet[25] = 0x01

	binary.BigEndian.PutUint16(packet[26:28], xorPort)
	binary.BigEndian.PutUint32(packet[28:32], xorIP)
	return packet
}

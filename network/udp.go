package network

import (
	"fmt"
	"net"
)
func StartUDPServer()(*net.UDPConn,error){
	addr, err := net.ResolveUDPAddr("udp4", ":3478");
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp4", addr)

	if err != nil {
		return nil, err
	}
	fmt.Println("UDP server ac--> :3478")
	return conn, nil
}
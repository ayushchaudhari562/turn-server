package main

import (
	"fmt"
	"turn-server/network"
	"turn-server/stun"
	"turn-server/turn"
)

func main() {
	conn, err := network.StartUDPServer()

	if err != nil {
		panic(err)
	}
	defer conn.Close()
	buffer := make([]byte, 1500)
	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			fmt.Println("Read error:", err)
			continue
		}

		fmt.Printf(
			"Received %d bytes from %s\n",
			n,
			clientAddr,
		)
		header, err := stun.ParserHeader(buffer[:n])

		if err != nil {
			fmt.Println("STUN parse error:", err)
			continue
		}

		fmt.Printf("Message Type   : 0x%04x\n", header.MessageType)
		fmt.Printf("Message Length : %d\n", header.MessageLength)
		fmt.Printf("Magic Cookie   : 0x%08x\n", header.MagicCookie)
		fmt.Printf("Transaction ID : %x\n", header.TransactionID)
		if header.MessageType == 0x0001 {

			response := stun.CreateBindingResponse(
				header.TransactionID,
				clientAddr,
			)

			_, err := conn.WriteToUDP(
				response,
				clientAddr,
			)
			if err != nil {
				fmt.Println("Response error: ", err)
				continue
			}
			fmt.Println("STUN Binding Response sent \n")
		}
            //turn server 
		if header.MessageType == 0x0003 {
			allocation, err := turn.CreateAllocation(clientAddr)
			if err != nil {
				fmt.Println("Allocation error: ", err)
				continue
			}
    		fmt.Println("Relay created:", allocation.RelayAddr)
			response := turn.CreateAllocateResponse(
				header.TransactionID,
				allocation.RelayAddr,
			)
			if response == nil {
				fmt.Println("Failed to create Allocate Response")
				continue
			}
			_, err = conn.WriteToUDP(
				response,
				clientAddr,
			)
			if err != nil {
				fmt.Println("Allocate response error:: ", err)
				continue
			}
			fmt.Println("Allocate Response sent:: ")
		}
	}
}

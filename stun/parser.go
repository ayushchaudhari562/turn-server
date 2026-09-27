package stun

import(
	"encoding/binary"
	"fmt"
)
const MagicCookie uint32 = 0x2112A442;


func ParserHeader (data []byte)(*Header ,error){
	if(len(data)<20){
		return nil, fmt.Errorf("STUN packet too small");
	}
	header := &Header{};
	header.MessageType = binary.BigEndian.Uint16(data[0:2]);
	header.MessageLength = binary.BigEndian.Uint16(data[2:4]);
	header.MagicCookie = binary.BigEndian.Uint32(data[4:8]);
	copy(header.TransactionID[:], data[8:20]);
	if header.MagicCookie != MagicCookie {
		return nil, fmt.Errorf("invalid STUN magic cookie")
	}
	return header, nil;
}

//magicCookie data info ::

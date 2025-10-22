package challenge

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
)

type Challenge struct {
	Id			uint64	`json:"id"`
	Nonce 		string 	`json:"nonce"` 		//32B hex
	Difficulty 	uint 	`json:"difficulty"`
	Solution 	string 	`json:"solution"` 	//32B hex
	Result 		string	`json:"result"` 	//32B hex
}

func New() *Challenge { 
	chall := Challenge {
		Id:			binary.LittleEndian.Uint64(rand_bytes(8)),
		Nonce:		hex.EncodeToString(rand_bytes(32)),
		Difficulty:	4,
		Solution:	"",
		Result:		"",
	}
	return &chall
}

func rand_bytes(n uint) []byte {
	r_bytes := make([]byte, n)	
	rand.Read(r_bytes)
	
	return r_bytes
}

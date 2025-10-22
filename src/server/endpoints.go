package server

import (
	"encoding/json"
	"net/http"
	"log"
	"strconv"

	"purgatory/challenge"
)

func New_chall(resp http.ResponseWriter, req *http.Request) {
	chall := challenge.New()
	
	log.Println(chall)

	chall_json, err := json.Marshal(chall)
	if err != nil {
		http.Error(resp, "Error creating the challenge json", 500)
	}

	resp.Header().Set("Content-Type", "application/json")
	resp.Header().Set("Content-Length", strconv.Itoa(len(chall_json)))
	resp.WriteHeader(200)
	resp.Write(chall_json)
}

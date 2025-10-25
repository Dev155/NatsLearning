package main

import (
	"encoding/json"
	"fmt"
	"learningnats/models"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	conn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		panic(err)
	}

	var payload models.Message
	var count int

	payload.Data = "Sending data"
	defer conn.Close()
	fmt.Print("Connected to nats")
	for {

		payload.ID = count
		data, _ := json.Marshal(payload)
		_, err := conn.Request("intros", data, 500*time.Millisecond)
		time.Sleep(1 * time.Second)
		if err != nil {
			log.Printf("subscribe error: %v", err)
			continue
		}
		count++

		time.Sleep(1 * time.Second)
		log.Printf("Sent message: %s", string(data))

	}

}

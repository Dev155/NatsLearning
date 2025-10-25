package main

import (
	"encoding/json"
	"learningnats/models"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	pl := &models.Message{
		Data: "Publishing data",
	}
	count := 0
	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		panic(err)
	}

	defer nc.Close()

	for {
		pl.ID = count
		data, _ := json.Marshal(pl)

		reply, err := nc.Request("intros", data, 500*time.Millisecond)
		time.Sleep(1 * time.Second)
		if err != nil {
			log.Printf("Error during request: %v", err)
			continue
		}
		count++
		//json.Unmarshal(reply.Data, pl)
		log.Printf("Received message :- %s", reply.Data)
	}

}

package main

import (
	"encoding/json"
	"fmt"
	"learningnats/models"

	"github.com/nats-io/nats.go"
)

func main() {

	conn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		panic(err)
	}

	defer conn.Close()

	conn.QueueSubscribe("intros", "zip1", func(msg *nats.Msg) {
		pl := models.Message{}

		json.Unmarshal(msg.Data, &pl)
		reply := fmt.Sprintf("Ack message # %v", pl.ID)
		msg.Respond([]byte(reply))
		fmt.Printf("I got Message %s ID: %d\n", pl.Data, pl.ID)
	})

	select {}

}

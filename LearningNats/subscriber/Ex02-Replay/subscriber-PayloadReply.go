package main

import (
	"encoding/json"
	"fmt"
	"learningnats/models"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {

	var payload models.Message
	// This is just a placeholder file to make the subscriber module valid.
	conn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		panic(err)
	}

	conn.Subscribe("intros", func(msg *nats.Msg) {
		json.Unmarshal(msg.Data, &payload)
		replyPayload := models.Message{
			Data: fmt.Sprintf("Received data %d", payload.ID),
			ID:   payload.ID,
		}
		replyData, _ := json.Marshal(replyPayload)
		msg.Respond(replyData)
		fmt.Printf("I got the message: %s\n", string(msg.Data))
	})

	time.Sleep(1 * time.Second)

	select {}

}

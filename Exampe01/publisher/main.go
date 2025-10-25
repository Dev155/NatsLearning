package main

import (
	"NatsLearningExample01/Exampe01/models"
	"encoding/json"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	conn, err := nats.Connect("0.0.0.0:4222")
	if err != nil {
		log.Fatalf("can't connect to NATS %v", err)

	}

	//close the connection
	defer conn.Close()
	count := 0
	payload := &models.Payload{
		Data: "Hello World!",
	}
	//We will keep sending messages
	for {
		payload.Count = count
		data, _ := json.Marshal(payload)
		//data := fmt.Sprintf("Hellow World, count is %v", count)
		//When we want reply from the message we sent we use Request method to get the reply from subscribers
		reply, err := conn.Request("intro", data, 500*time.Millisecond)
		time.Sleep((1 * time.Second))
		if err != nil {
			log.Printf("error sending message count = %v,err: %v", count, err)
			continue
		}

		count++
		log.Printf("sent message %v got reply %v", count, string(reply.Data))

	}
}

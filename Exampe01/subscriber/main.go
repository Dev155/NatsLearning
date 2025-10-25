package main

import (
	"NatsLearningExample01/Exampe01/models"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
)

// func main() {
// 	conn, err := nats.Connect("0.0.0.0:4222")
// 	if err != nil {
// 		log.Fatalf("can't connect to NATS %v", err)

// 	}

// 	//close the connection
// 	defer conn.Close()
// 	// for {
// 	// 	conn.Subscribe("intro", func(msg *nats.Msg) {
// 	// 		fmt.Printf("Igot the message %s\n", msg.Data)
// 	// 	})
// 	// }

// 	conn.Subscribe("intro", func(msg *nats.Msg) {
// 		pl := models.Payload{}
// 		json.Unmarshal(msg.Data, &pl)
// 		fmt.Println(pl.Count)
// 		// var count int
// 		// var temp string
// 		// data := string(msg.Data)
// 		// fmt.Sscan(data, "%s %v", &temp, &count)
// 		reply := fmt.Sprintf("ack message H %v", pl.Count)
// 		//bekow function responds to the rmessage that it gets
// 		msg.Respond([]byte(reply))
// 		fmt.Printf("I got the message %s\n", msg.Data)
// 	})
// 	time.Sleep(30 * time.Second)
// 	//We will keep sending messages
// 	// for {
// 	// 	conn.Publish("intro", []byte("HelloWorld!"))
// 	// 	time.Sleep((1 * time.Second))
// 	// }
// }

func main() {
	conn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		log.Printf("cannot connnect to NATS %v", err)
	}

	sub, err := conn.QueueSubscribe("intro", "zip1", func(msg *nats.Msg) {
		pl := models.Payload{}
		json.Unmarshal(msg.Data, &pl)
		fmt.Println(pl.Count)
		// var count int
		// var temp string
		// data := string(msg.Data)
		// fmt.Sscan(data, "%s %v", &temp, &count)
		reply := fmt.Sprintf("ack message H %v", pl.Count)
		//bekow function responds to the rmessage that it gets
		msg.Respond([]byte(reply))
		fmt.Printf("I got the message %s\n", msg.Data)
	})

	if err != nil {
		log.Printf("cannot subscribes  to NATS queue %v", err)
	}
	time.Sleep(30 * time.Second)
	defer sub.Unsubscribe()

}

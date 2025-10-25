package main

// import (
// 	"fmt"
// 	"log"
// 	"time"

// 	"github.com/nats-io/nats.go"
// )

// func main() {
// 	conn, err := nats.Connect(nats.DefaultURL)
// 	if err != nil {
// 		panic(err)
// 	}
// 	count := 0

// 	for {
// 		data := fmt.Sprintf("Sending data %v", count)
// 		//msg := "Hello  sending message - count: " + string(rune(count))
// 		reply, err := conn.Request("intros", []byte(data), 500*time.Millisecond)
// 		time.Sleep(1 * time.Second)
// 		if err != nil {
// 			log.Printf("Error during request: %v", err)
// 			continue
// 		}
// 		count++

// 		log.Printf("Got reply: %s", string(reply.Data))

// 	}

// }

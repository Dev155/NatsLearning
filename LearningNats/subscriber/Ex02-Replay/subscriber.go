package main

// // import (
// // 	"fmt"
// // 	"log"

// // 	"github.com/nats-io/nats.go"
// // )

// // func main() {
// // 	// This is just a placeholder file to make the subscriber module valid.
// // 	conn, err := nats.Connect(nats.DefaultURL)
// // 	if err != nil {
// // 		panic(err)
// // 	}
// // 	defer conn.Close()
// // 	fmt.Print("Connected to nats")
// // 	_, err = conn.Subscribe("intros", func(msg *nats.Msg) {
// // 		// Do nothing
// // 		fmt.Print("Received msg")
// // 		var count int
// // 		//var temp string
// // 		data := string(msg.Data)
// // 		fmt.Sscanf(data, "Sending data %d", &count)
// // 		replyData := fmt.Sprintf("Received data %d", count)
// // 		msg.Respond([]byte(replyData))
// // 		fmt.Printf("I got message :- %s", data)
// // 	})

// // 	if err != nil {
// // 		log.Fatalf("subscribe error: %v", err)

// // 	}

// // 	if err := conn.Flush(); err != nil {
// // 		log.Fatalf("flush error: %v", err)
// // 	}

// // 	fmt.Println("Subscribed to 'intros', waiting for messages...")

// // }

// // ...existing code...
// package main

// import (
// 	"fmt"
// 	"log"

// 	"github.com/nats-io/nats.go"
// )

// // ...existing code...
// func main() {
// 	// This is just a placeholder file to make the subscriber module valid.
// 	conn, err := nats.Connect(nats.DefaultURL)
// 	if err != nil {
// 		panic(err)
// 	}
// 	defer conn.Close()
// 	fmt.Println("Connected to nats")

// 	// Subscribe and check for errors
// 	_, err = conn.Subscribe("intros", func(msg *nats.Msg) {
// 		fmt.Println("Received msg")
// 		var count int
// 		data := string(msg.Data)
// 		fmt.Sscanf(data, "Sending data %d", &count)
// 		replyData := fmt.Sprintf("Received data %d", count)
// 		// respond to requester
// 		_ = msg.Respond([]byte(replyData))
// 		fmt.Printf("I got message :- %s\n", data)
// 	})
// 	if err != nil {
// 		log.Fatalf("subscribe error: %v", err)
// 	}

// 	// Ensure the subscription is propagated to the server
// 	if err := conn.Flush(); err != nil {
// 		log.Fatalf("flush error: %v", err)
// 	}

// 	fmt.Println("Subscribed to 'intros', waiting for messages...")

// 	// Keep the program running so it can receive messages
// 	select {}
// }

// // ...existing code...

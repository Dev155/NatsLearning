package main

import (
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

func main() {
	conn, err := nats.Connect("0.0.0.0:4222")
	if err != nil {
		panic(err)
	}

	conn.Subscribe("intros", func(msg *nats.Msg) {
		fmt.Printf("I got the message: %s", string(msg.Data))
	})

	time.Sleep(1 * time.Second)

}

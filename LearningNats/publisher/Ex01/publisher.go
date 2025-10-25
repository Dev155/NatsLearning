package main

import (
	"time"

	nats "github.com/nats-io/nats.go"
)

func init() {

}

func main() {
	conn, err := nats.Connect("0.0.0.0:4222")
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	for {
		conn.Publish("intros", []byte("Hello World"))
		time.Sleep(1 * time.Second)
	}
}

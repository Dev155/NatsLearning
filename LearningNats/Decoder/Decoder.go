package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	resp, err := http.Get("http://localhost:8080/stream")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	dec := json.NewDecoder(resp.Body)
	for {
		var it Item
		if err := dec.Decode(&it); err != nil {
			// EOF => stream ended; other errors => handle
			break
		}
		// process item immediately; memory holds only one item at a time
		fmt.Fprintln(os.Stdout, it.ID, it.Name)
	}
}

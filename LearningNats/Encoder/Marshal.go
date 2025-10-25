package main

// import (
// 	"encoding/json"
// 	"fmt"
// 	"os"
// )

// type Item struct {
// 	ID   int    `json:"id"`
// 	Name string `json:"name"`
// }

// func main() {
// 	// pretend we loaded many items into memory
// 	items := make([]Item, 100000) // large slice
// 	for i := range items {
// 		items[i] = Item{ID: i, Name: fmt.Sprintf("item-%d", i)}
// 	}

// 	// Marshal creates one big []byte containing the whole JSON array
// 	b, err := json.Marshal(items)
// 	if err != nil {
// 		panic(err)
// 	}

// 	// write at once
// 	if _, err := os.Stdout.Write(b); err != nil {
// 		panic(err)
// 	}
// }

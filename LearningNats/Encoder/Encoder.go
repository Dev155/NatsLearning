package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

/*
Streaming JSON responses in different ways:
1. Marshal entire slice at once (high memory usage).
2. Stream individual JSON objects (low memory usage).
3. Stream JSON array elements one by one (moderate memory usage).
	json.Marshal builds one big []byte for the whole slice in memory; that single, contiguous marshal pass is implemented in C/Go and is often faster per-byte than many small operations.
	Your stream handlers call enc.Encode per item and (in your HTTP code) flush each item. That means:
	many small writes into the ResponseWriter (many Write syscalls / net buffering),
	repeated reflection/encoding overhead per item,
	extra bytes (newlines, separators),
	flushing forces the HTTP stack to push data sooner (slower).
	Trade-off: marshal is faster but uses much more memory (O(n)). Encoder streaming keeps memory low but costs CPU / IO overhead for many writes.
*/

type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func streamHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	w.Header().Set("Content-Type", "application/x-ndjson") // or application/json for arrays
	flusher, _ := w.(http.Flusher)

	enc := json.NewEncoder(w)

	// simulate streaming many records
	for i := 0; i < 1000000; i++ {
		item := Item{ID: i, Name: fmt.Sprintf("item-%d", i)}
		if err := enc.Encode(item); err != nil {
			return
		}
		// optional: flush so the client receives data immediately
		flusher.Flush()
		// simulate delay
		//time.Sleep(1 * time.Millisecond)
	}
	w.Write([]byte(fmt.Sprintf("\n// Time taken: %v\n", time.Since(start))))
}

func arrayStreamHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	w.Header().Set("Content-Type", "application/json")
	flusher, _ := w.(http.Flusher)

	w.Write([]byte("[")) // start array
	first := true
	enc := json.NewEncoder(w)
	for i := 0; i < 1000000; i++ {
		if !first {
			w.Write([]byte(",")) // separator between items
		}
		item := map[string]interface{}{"id": i, "name": fmt.Sprintf("item-%d", i)}
		enc.Encode(item) // enc.Encode writes the JSON for the item (adds newline)
		first = false
		flusher.Flush()
	}
	w.Write([]byte("]")) // end array
	w.Write([]byte(fmt.Sprintf("\n// Time taken: %v\n", time.Since(start))))
}

func marshal(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	w.Header().Set("Content-Type", "application/json")
	items := make([]Item, 1000000)
	for i := range items {
		items[i] = Item{ID: i, Name: fmt.Sprintf("item-%d", i)}
	}
	b, err := json.Marshal(items)
	if err != nil {
		http.Error(w, "Error marshaling JSON", http.StatusInternalServerError)
		return
	}
	w.Write(b)
	w.Write([]byte(fmt.Sprintf("\n// Time taken: %v\n", time.Since(start))))

	//items := make([]Item, 100000) // large slice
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
}
func main() {
	http.HandleFunc("/marshal", marshal)
	http.HandleFunc("/array-stream", arrayStreamHandler)
	http.HandleFunc("/stream", streamHandler)
	http.ListenAndServe(":8080", nil)
}

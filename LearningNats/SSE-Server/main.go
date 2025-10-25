package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func sseHandler(w http.ResponseWriter, r *http.Request) {
	// Headers required for SSE
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	ctx := r.Context()
	id := 0

	for {
		select {
		case <-ctx.Done():
			log.Println("client disconnected")
			return
		case t := <-ticker.C:
			log.Println("Sending event at", t)
			log.Println("ID:", id)
			id++
			// send an event: id and data
			fmt.Fprintf(w, "id: %d\n", id)
			fmt.Fprintf(w, "data: %s\n\n", t.Format(time.RFC3339))
			flusher.Flush()
		}
	}
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html>
<head>
  <title>SSE Client</title>
</head>	
<body>
  <h1>SSE Client</h1>
  <div id="events"></div>

  </body>
</html>
`)
	})

	//const es = new EventSource('localhost:8080/events');
	http.HandleFunc("/events", sseHandler)
	log.Println("SSE server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

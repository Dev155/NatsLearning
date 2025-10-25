package main

import (
	"bytes"
	"encoding/json"
	"io"
	"io/ioutil"
	"testing"
)

const benchCount = 10000 // adjust for quicker/fuller runs

func makeItems(n int) []Item {
	items := make([]Item, n)
	for i := 0; i < n; i++ {
		items[i] = Item{ID: i, Name: "item-name"}
	}
	return items
}

func BenchmarkMarshalToBuffer(b *testing.B) {
	items := makeItems(benchCount)
	var buf bytes.Buffer
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		b.StopTimer()
		// simulate work that prepares items (none here)
		b.StartTimer()
		bts, err := json.Marshal(items)
		if err != nil {
			b.Fatalf("marshal error: %v", err)
		}
		if _, err := buf.Write(bts); err != nil {
			b.Fatalf("write error: %v", err)
		}
	}
}

func BenchmarkEncodeNDJSONToBuffer(b *testing.B) {
	items := makeItems(benchCount)
	var buf bytes.Buffer
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		enc := json.NewEncoder(&buf)
		for j := 0; j < len(items); j++ {
			if err := enc.Encode(items[j]); err != nil {
				b.Fatalf("encode error: %v", err)
			}
		}
	}
}

func BenchmarkEncodeNDJSONToDiscard(b *testing.B) {
	items := makeItems(benchCount)
	enc := json.NewEncoder(ioutil.Discard)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < len(items); j++ {
			if err := enc.Encode(items[j]); err != nil {
				b.Fatalf("encode error: %v", err)
			}
		}
	}
}

func BenchmarkEncodeNDJSONToWriteCloserBuffer(b *testing.B) {
	items := makeItems(benchCount)
	var buf bytes.Buffer
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Reset()
		wc := nopCloserWriter{&buf} // wrap buffer so we have a WriteCloser
		enc := json.NewEncoder(wc)
		for j := 0; j < len(items); j++ {
			if err := enc.Encode(items[j]); err != nil {
				b.Fatalf("encode error: %v", err)
			}
		}
		// simulate caller closing writer
		_ = wc.Close()
	}
}

// helper to simulate HTTP writer without flush overhead (optional)
type nopCloserWriter struct{ io.Writer }

func (nopCloserWriter) Close() error { return nil }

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

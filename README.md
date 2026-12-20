# TTL Replay

Simulate expiring key reads and overwrites against a deterministic clock.

**Go 1.22+** · Standard library · Expiration policies

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a read before and at expiry. To try your own data, send one JSON object to standard input.

```json
{"lifetime":3,"ops":[{"kind":"put","at":1,"key":"a","value":"tea"},{"kind":"get","at":3,"key":"a"},{"kind":"get","at":4,"key":"a"}]}
```

The result is written to standard output.

```json
["tea",null]
```

## How it works

Each put stores a value and its start time. A get emits the stored value or null. Elapsed time at least equal to the shared lifetime expires that entry. Expired entries are removed lazily on read.

Read [the implementation](read_trace.go) and [the test cases](read_trace_test.go) together. The tests also cover an unknown key and an invalid lifetime. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Add an explicit delete event and count expirations.

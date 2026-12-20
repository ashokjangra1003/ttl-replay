package main

import (
	"fmt"
)

type Op struct {
	Kind  string `json:"kind"`
	Key   string `json:"key"`
	Value string `json:"value"`
	At    int    `json:"at"`
}

type Input struct {
	Lifetime int  `json:"lifetime"`
	Ops      []Op `json:"ops"`
}

// ReadTrace simulates expiring key reads and overwrites against a deterministic clock.
func ReadTrace(in Input) ([]*string, error) {
	var zero []*string
	if in.Lifetime <= 0 {
		return zero, fmt.Errorf("nonpositive lifetime")
	}
	store := map[string]Op{}
	out := []*string{}
	prev := 0
	for _, op := range in.Ops {
		if op.At < prev || op.Key == "" {
			return zero, fmt.Errorf("check time and key")
		}
		prev = op.At
		switch op.Kind {
		case "put":
			store[op.Key] = op
		case "get":
			item, ok := store[op.Key]
			if !ok || op.At-item.At >= in.Lifetime {
				delete(store, op.Key)
				out = append(out, nil)
			} else {
				v := item.Value
				out = append(out, &v)
			}
		default:
			return zero, fmt.Errorf("unknown operation")
		}
	}
	return out, nil
}

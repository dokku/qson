//go:build ignore

// genfixtures records the output of a real fastfishio/qson release for
// every query in testdata/legacy_inputs.json, so legacy_test.go can check
// LegacyToJSON against it.
//
// Copy this file into a throwaway main module that requires exactly one
// qson version, then run it by file name:
//
//	go run genfixtures.go <inputs.json> <output.json>
//
// A panic is recorded as an error.
package main

import (
	"encoding/json"
	"os"

	"github.com/fastfishio/qson"
)

// fixture is one recorded result.
type fixture struct {
	Query  string  `json:"query"`
	Output *string `json:"output"`
	Error  bool    `json:"error"`
}

func main() {
	if len(os.Args) != 3 {
		os.Stderr.WriteString("usage: go run genfixtures.go <inputs.json> <output.json>\n")
		os.Exit(2)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	var queries []string
	if err := json.Unmarshal(data, &queries); err != nil {
		panic(err)
	}

	fixtures := make([]fixture, 0, len(queries))
	for _, query := range queries {
		fixtures = append(fixtures, record(query))
	}

	out, err := json.MarshalIndent(fixtures, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(os.Args[2], append(out, '\n'), 0o644); err != nil {
		panic(err)
	}
}

// record runs qson.ToJSON on query, turning a panic into an error.
func record(query string) (f fixture) {
	f.Query = query
	defer func() {
		if recover() != nil {
			f.Output = nil
			f.Error = true
		}
	}()

	b, err := qson.ToJSON(query)
	if err != nil {
		f.Error = true
		return f
	}
	s := string(b)
	f.Output = &s
	return f
}

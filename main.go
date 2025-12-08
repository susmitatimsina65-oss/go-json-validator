package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func validate(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var v interface{}
	return json.NewDecoder(f).Decode(&v)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go-json-validator <file.json>")
		os.Exit(1)
	}
	for _, path := range os.Args[1:] {
		if err := validate(path); err != nil {
			fmt.Printf("INVALID %s: %v\n", path, err)
		} else {
			fmt.Printf("VALID   %s\n", path)
		}
	}
}

func validateBytes(data []byte) error {
	var v interface{}
	return json.Unmarshal(data, &v)
}

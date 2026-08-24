package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

type ioc struct {
	Type  string
	Value string
	Tags  string
}

var iocDB = []ioc{
	{"hash", "e3b0c44298fc1c149afbf4c8996fb924", "known-malware"},
	{"hash", "d41d8cd98f00b204e9800998ecf8427e", "empty-file-test"},
	{"ip", "10.0.0.1", "internal"},
	{"domain", "malware-test.example", "suspicious"},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: threat-intelligence <file|ip|domain> [value]")
		os.Exit(1)
	}
	query := os.Args[1]
	value := ""
	if len(os.Args) > 2 {
		value = os.Args[2]
	}
	if query == "file" {
		data, err := os.ReadFile(value)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		h := sha256.Sum256(data)
		value = hex.EncodeToString(h[:])
		query = "hash"
	}
	matches := 0
	for _, i := range iocDB {
		if i.Type == query && strings.EqualFold(i.Value, value) {
			fmt.Printf("MATCH: %s %s [%s]\n", i.Type, i.Value, i.Tags)
			matches++
		}
	}
	if matches == 0 {
		fmt.Printf("no matches for %s:%s\n", query, value)
	} else {
		fmt.Printf("\n%d IOC match(es)\n", matches)
		os.Exit(1)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {

	info, err := GetInfo()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting MDM info: %v\n", err)
		os.Exit(1)
	}

	jsonOutput, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error marshalling to JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(jsonOutput))
}

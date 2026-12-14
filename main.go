package main

import (
	"fmt"
	"os"
)

func main() {
	// Read input text from sample.txt
	inputBytes, err := os.ReadFile("sample.txt")
	if err != nil {
		fmt.Println("Error reading sample.txt:", err)
		return
	}

	input := string(inputBytes)

	// Process the text
	output := ProcessText(input)

	// Write processed text to result.txt
	err = os.WriteFile("result.txt", []byte(output), 0644)
	if err != nil {
		fmt.Println("Error writing result.txt:", err)
		return
	}
}

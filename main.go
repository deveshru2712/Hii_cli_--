package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// Create a reader to listen for user input
	reader := bufio.NewReader(os.Stdin)

	items := []string{}

	fmt.Println("Simple Ping CLI")
	fmt.Println("Type 'hello' to be greeted, 'list' to see inputs, 'exit' to quit.")
	fmt.Println("---------------------------------------------------------------")

	for {
		fmt.Print("> ") 

		text, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading input:", err)
			continue
		}

		input := strings.TrimSpace(text)

		if input == "" {
			continue
		}

		if input == "exit" {
			fmt.Println("Goodbye!")
			break
		}

		if input == "hello" {
			fmt.Println("hii devesh")
			items = append(items, input)
			continue
		}

		if input == "list" {
			fmt.Println("You’ve entered:")
			for i, v := range items {
				fmt.Printf("%d. %s\n", i+1, v)
			}
			continue
		}

		items = append(items, input)
	}
}

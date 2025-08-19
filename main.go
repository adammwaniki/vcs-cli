package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/adammwaniki/vcs-cli/handler"
)

// Current note context
var CurrentNote string

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Welcome to VCS Notes Manager")
	handler.PrintHelp()

	for {
		// Show prompt with current note context
		if CurrentNote != "" {
			fmt.Printf("vcs[%s]> ", CurrentNote)
		} else {
			fmt.Print("vcs> ")
		}

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		if input == "exit" || input == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		args := strings.Fields(input)
		cmd := args[0]
		cmdArgs := args[1:]

		// Run command and capture if CurrentNote should be updated
		updatedNote := handler.HandleCommandWithContext(cmd, cmdArgs, CurrentNote)

		// If handler tells us there’s a new note context, update it
		if updatedNote != "" {
			CurrentNote = updatedNote
		}
	}
}

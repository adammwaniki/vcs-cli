package handler

import (
	"bufio"
	"fmt"
	"os"

	"github.com/adammwaniki/vcs-cli/utils"
)

// Handles all commands without context updates
func HandleCommand(command string, args []string) {
	switch command {
	case "help":
		PrintHelp()
	default:
		fmt.Println("Unknown command:", command)
	}
}

// Handles all commands, returns updated CurrentNote if applicable
func HandleCommandWithContext(command string, args []string, currentNote string) string {
	switch command {

	// ---------------- CREATE ----------------
	case "create":
		if len(args) < 1 {
			fmt.Println("Usage: create <file>")
			return currentNote
		}
		noteName := args[0]
		fmt.Println("Enter note content (type 'xsave' on a new line to save):")
		content := readMultiLineInput()
		hash, err := utils.SaveSnapshot(noteName, content)
		if err != nil {
			fmt.Println("Error creating note:", err)
			return currentNote
		}
		fmt.Println("Note created with snapshot:", hash)
		return noteName // update context

	// ---------------- VIEW ----------------
	case "view":
		if len(args) < 1 {
			if currentNote == "" {
				fmt.Println("Usage: view <file>")
				return currentNote
			}
			args = []string{currentNote}
		}
		noteName := args[0]
		content, err := utils.GetLatestFileContent(noteName)
		if err != nil {
			fmt.Println("Error:", err)
		} else {
			fmt.Println("\n---", noteName, "---")
			fmt.Println(content)
		}
		return currentNote

	// ---------------- EDIT / OVERWRITE ----------------
	case "edit", "overwrite":
		if len(args) < 1 {
			if currentNote == "" {
				fmt.Printf("Usage: %s <file>\n", command)
				return currentNote
			}
			args = []string{currentNote}
		}
		noteName := args[0]
		var current string
		var err error

		if command == "edit" {
			current, err = utils.GetLatestFileContent(noteName)
			if err != nil {
				current = "" // new file or no content
			}
		}

		if command == "overwrite" || command == "edit" {
			fmt.Println("Existing content (edit mode):")
			fmt.Println(current)
		}

		fmt.Println("Type note content (type 'xsave' on a new line to save):")
		newContent := readMultiLineInput()
		finalContent := newContent
		if command == "append" || command == "edit" {
			finalContent = current + newContent
		}

		hash, err := utils.SaveSnapshot(noteName, finalContent)
		if err != nil {
			fmt.Println("Error saving snapshot:", err)
			return currentNote
		}
		fmt.Println("Snapshot saved:", hash)
		return noteName // update context

	// ---------------- LIST NOTES ----------------
	case "list":
		notes, err := utils.ListAllNotes()
		if err != nil {
			fmt.Println("Error:", err)
			return currentNote
		}
		if len(notes) == 0 {
			fmt.Println("No notes found.")
			return currentNote
		}
		fmt.Println("Available notes:")
		for _, n := range notes {
			fmt.Println(" -", n)
		}
		return currentNote

	// ---------------- LIST SNAPSHOTS ----------------
	case "list_snaps":
		if len(args) < 1 {
			if currentNote == "" {
				fmt.Println("Usage: list_snaps <file>")
				return currentNote
			}
			args = []string{currentNote}
		}
		noteName := args[0]
		snaps, err := utils.ListSnapshots(noteName)
		if err != nil {
			fmt.Println("Error:", err)
			return currentNote
		}
		if len(snaps) == 0 {
			fmt.Println("No snapshots for", noteName)
			return currentNote
		}
		fmt.Println("Snapshots for", noteName, ":")
		for i, s := range snaps {
			fmt.Printf("%d. %s\n", i+1, s)
		}
		return currentNote

	// ---------------- SNAP ----------------
	case "snap":
		if len(args) < 2 {
			fmt.Println("Usage: snap <view|restore> <snapshot hash>")
			return currentNote
		}
		action := args[0]
		snapHash := args[1]

		noteName, err := utils.FindNoteBySnapshot(snapHash)
		if err != nil {
			fmt.Println("Snapshot not found:", err)
			return currentNote
		}

		switch action {
		case "view":
			content, err := utils.GetSnapshotContent(noteName, snapHash+".gob")
			if err != nil {
				fmt.Println("Error viewing snapshot:", err)
			} else {
				fmt.Println("\n--- Snapshot content ---")
				fmt.Println(content)
			}
			return currentNote
		case "restore":
			if err := utils.RestoreSnapshot(noteName, snapHash+".gob"); err != nil {
				fmt.Println("Error restoring snapshot:", err)
				return currentNote
			}
			fmt.Println("Restored", noteName, "to snapshot", snapHash)
			return noteName // update context
		default:
			fmt.Println("Invalid snap action:", action)
			return currentNote
		}

	// ---------------- USE ----------------
	case "use":
		if len(args) < 1 {
			fmt.Println("Usage: use <file>")
			return currentNote
		}
		noteName := args[0]
		// Verify it exists
		_, err := utils.GetLatestFileContent(noteName)
		if err != nil {
			fmt.Println("Error: note does not exist or has no content yet")
			return currentNote
		}
		fmt.Println("Now using note:", noteName)
		return noteName

	// ---------------- HELP ----------------
	case "help":
		PrintHelp()
		return currentNote

	// ---------------- UNKNOWN ----------------
	default:
		HandleCommand(command, args)
		return currentNote
	}
}

// Reads multiline input until 'xsave'
func readMultiLineInput() string {
	scanner := bufio.NewScanner(os.Stdin)
	var input string
	for scanner.Scan() {
		line := scanner.Text()
		if line == "xsave" {
			break
		}
		input += line + "\n"
	}
	return input
}

// Prints help message
func PrintHelp() {
	fmt.Println("  VCS CLI Notes Manager - Help Menu:")
	fmt.Println("  Usage: <command> [arguments]")
	fmt.Println()
	fmt.Println("==========================================================================================")
	fmt.Println()
	fmt.Println("  create <file>             Create a new note file and open for editing")
	fmt.Println("  view [file]               View the latest content of a note (defaults to current note)")
	fmt.Println("  edit [file]               Edit the note (append to it) (defaults to current note)")
	fmt.Println("  overwrite [file]          Overwrite an existing note (defaults to current note)")
	fmt.Println("  list                      List all note files")
	fmt.Println()
	fmt.Println("  list_snaps [file]         List all snapshots for a note (default is current note)")
	fmt.Println("  snap view <snapshot>      View the content of a specific snapshot")
	fmt.Println("  snap restore <snapshot>   Restore a note to a specific snapshot")
	fmt.Println()
	fmt.Println("  use <file>                Switch context to a note manually")
	fmt.Println()
	fmt.Println("  help                      Show this help message")
	fmt.Println("  exit / quit               Exit the session")
	fmt.Println()
	fmt.Println("Type 'xsave' on a new line and hit enter to save and exit the typing content of a note.")
}

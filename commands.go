package main

import (
	"fmt"
)

var commands = map[string]string{
	"config":   "Get and set a username.",
	"add":      "Add a file to the index.",
	"log":      "Show commit logs.",
	"commit":   "Save changes.",
	"checkout": "Restore a file.",
}

var commandOrder = []string{
	"config",
	"add",
	"log",
	"commit",
	"checkout",
}

func printHelp() {

	fmt.Println("These are SVCS commands:")

	for _, cmd := range commandOrder {
		fmt.Printf("%-11s%s\n", cmd, commands[cmd])
	}
}

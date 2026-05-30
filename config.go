package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func handleConfig() {

	if len(os.Args) == 2 {

		data, err := os.ReadFile(configFile)

		if err != nil || len(data) == 0 {
			fmt.Println("Please, tell me who you are.")
			return
		}

		fmt.Printf("The username is %s.\n", strings.TrimSpace(string(data)))
		return
	}

	// config username
	username := os.Args[2]

	err := os.WriteFile(configFile, []byte(username), 0644)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("The username is %s.\n", username)
}

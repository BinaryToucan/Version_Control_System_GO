package main

import (
	"fmt"
	"log"
	"os"
)

func handleAdd() {

	if len(os.Args) == 2 {

		data, err := os.ReadFile(indexVcsFile)

		if err != nil || len(data) == 0 {
			fmt.Println("Add a file to the index.")
			return
		}

		fmt.Println("Tracked files:")
		fmt.Println(string(data))
		return
	}

	// add filename
	filename := os.Args[2]

	_, err := os.Stat(filename)

	if os.IsNotExist(err) {
		fmt.Printf("Can't find '%s'.\n", filename)
		return
	}

	file, err := os.OpenFile(indexVcsFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	_, err = file.WriteString(filename + "\n")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("The file '%s' is tracked.\n", filename)
}

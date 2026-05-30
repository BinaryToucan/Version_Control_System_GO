package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func handleCommit() {

	if len(os.Args) < 3 {
		fmt.Println("Message was not passed.")
		return
	}

	if !isChanged() {
		fmt.Println("Nothing to commit.")
		return
	}

	indexData, err := os.ReadFile(indexFile)
	if err != nil || len(indexData) == 0 {
		fmt.Println("Nothing to commit.")
		return
	}

	commitID := strconv.Itoa(getNextCommitID())
	commitPath := filepath.Join(commitDir, commitID)

	err = os.MkdirAll(commitPath, os.ModePerm)
	if err != nil {
		log.Fatal(err)
	}

	files := strings.Split(strings.TrimSpace(string(indexData)), "\n")

	for _, fileName := range files {
		copyFileToCommit(fileName, commitPath)
	}

	saveCommitMeta(commitPath, os.Args[2], indexData)

	fmt.Println("Changes are committed.")
}

func copyFileToCommit(fileName, commitPath string) {

	content, err := os.ReadFile(fileName)
	if err != nil {
		return
	}

	dest := filepath.Join(commitPath, filepath.Base(fileName))

	err = os.WriteFile(dest, content, 0644)
	if err != nil {
		log.Fatal(err)
	}
}

func saveCommitMeta(commitPath, message string, indexData []byte) {

	err := os.WriteFile(
		filepath.Join(commitPath, messageFile),
		[]byte(message),
		0644,
	)

	if err != nil {
		log.Fatal(err)
	}

	err = os.WriteFile(
		filepath.Join(commitPath, indexFile),
		indexData,
		0644,
	)

	if err != nil {
		log.Fatal(err)
	}
}

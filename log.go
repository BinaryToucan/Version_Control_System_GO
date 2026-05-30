package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func handleLog() {

	entries, err := os.ReadDir(commitDir)
	if err != nil || len(entries) == 0 {
		fmt.Println("No commits yet.")
		return
	}

	// сортировка по убыванию
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() > entries[j].Name()
	})

	authorBytes, err := os.ReadFile(configFile)
	author := "unknown"
	if err == nil {
		author = strings.TrimSpace(string(authorBytes))
	}

	for _, e := range entries {

		id := e.Name()

		msgBytes, err := os.ReadFile(filepath.Join(commitDir, id, messageFile))
		if err != nil {
			continue
		}

		fmt.Printf("commit %s\n", id)
		fmt.Printf("Author: %s\n", author)
		fmt.Printf("%s\n\n", strings.TrimSpace(string(msgBytes)))
	}
}

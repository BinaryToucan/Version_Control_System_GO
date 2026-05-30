package main

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func isChanged() bool {

	indexData, err := os.ReadFile(indexVcsFile)
	if err != nil || len(indexData) == 0 {
		return false
	}

	files := strings.Split(strings.TrimSpace(string(indexData)), "\n")

	entries, err := os.ReadDir(commitDir)
	if err != nil || len(entries) == 0 {
		return true
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() > entries[j].Name()
	})

	lastCommit := filepath.Join(commitDir, entries[0].Name())

	for _, file := range files {

		currentContent, err := os.ReadFile(file)
		if err != nil {
			return true
		}

		committedFile := filepath.Join(lastCommit, filepath.Base(file))

		oldContent, err := os.ReadFile(committedFile)

		// файла раньше не было
		if err != nil {
			return true
		}

		if string(currentContent) != string(oldContent) {
			return true
		}
	}

	return false
}

func getNextCommitID() int {
	path := commitDir

	entries, err := os.ReadDir(path)
	if err != nil {
		return 1 // если папки ещё нет
	}

	maxID := 0

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}

		id, err := strconv.Atoi(strings.TrimSpace(e.Name()))
		if err != nil {
			continue
		}

		if id > maxID {
			maxID = id
		}
	}

	return maxID + 1
}

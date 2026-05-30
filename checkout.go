package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

func handleCheckout() {

	if len(os.Args) < 3 {
		fmt.Println("Commit id was not passed.")
		return
	}

	id := os.Args[2]

	commitPath := filepath.Join(commitDir, id)

	// проверяем существование commit
	info, err := os.Stat(commitPath)
	if err != nil || !info.IsDir() {
		fmt.Println("Commit does not exist.")
		return
	}

	files, err := os.ReadDir(commitPath)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {

		name := file.Name()

		// пропускаем служебные файлы
		if name == messageFile || name == indexFile {
			continue
		}

		commitFile := filepath.Join(commitPath, name)

		content, err := os.ReadFile(commitFile)
		if err != nil {
			continue
		}

		// восстанавливаем файл
		err = os.WriteFile(name, content, 0644)
		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Printf("Switched to commit %s.\n", id)
}

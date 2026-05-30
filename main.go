package main

import (
	"fmt"
	"log"
	"os"
)

const (
	vcsDir       = "./vcs"
	commitDir    = "./vcs/commits"
	configFile   = "./vcs/config.txt"
	indexVcsFile = "./vcs/index.txt"
	logFile      = "./vcs/log.txt"
	messageFile  = "message.txt"
	indexFile    = "index.txt"
)

func main() {

	initVCS()

	if len(os.Args) < 2 || os.Args[1] == "--help" {
		printHelp()
		return
	}

	command := os.Args[1]

	switch command {

	case "config":
		handleConfig()

	case "add":
		handleAdd()

	case "commit":
		handleCommit()

	case "log":
		handleLog()

	case "checkout":
		handleCheckout()

	default:
		fmt.Printf("'%s' is not a SVCS command.", command)
	}
}

// Инициализация папок и файлов
func initVCS() {

	// Создаем папки
	dirs := []string{
		vcsDir,
		commitDir,
	}

	for _, dir := range dirs {

		err := os.MkdirAll(dir, os.ModePerm)
		if err != nil {
			log.Fatal(err)
		}
	}

	// Создаем файлы
	files := []string{
		configFile,
		indexVcsFile,
		logFile,
	}

	for _, fileName := range files {

		file, err := os.OpenFile(fileName, os.O_CREATE, 0644)
		if err != nil {
			log.Fatal(err)
		}

		file.Close()
	}
}

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	hoursInDay = 24
	fileMode   = 0644
)

// Essentially a rehashing of filePath.WalkDir
func recursiveReadDir(path string) error {
	files, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for _, file := range files {
		name := file.Name()
		fullPath := filepath.Join(path, name) // avoid Windows specific calls with "\\"
		if file.IsDir() {
			// If the file is a directory, call again recursively
			if err := recursiveReadDir(fullPath); err != nil {
				return err
			}
		} else {
			// If the file is not a directory, check its modified date
			fileInfo, err := os.Stat(fullPath)
			if err != nil {
				return err
			}
			diff := time.Since(fileInfo.ModTime())
			if diff.Hours() <= hoursInDay {
				fmt.Println(fullPath)
			}
		}
	}
	return nil
}

func echo(msg string) error {
	if _, err := fmt.Println(msg); err != nil {
		return err
	}
	return nil
}

func makeDirectory(path string) error {
	if strings.Contains(path, "/") || strings.Contains(path, "\\") {
		if err := os.MkdirAll(path, fileMode); err != nil {
			return err
		}
	} else {
		if err := os.Mkdir(path, fileMode); err != nil {
			log.Fatalf("Could not create directory at %s", path)
		}
	}
	return nil
}

func createBlankFile(filename string) error {
	blankBytes := []byte("")
	if err := os.WriteFile(filename, blankBytes, fileMode); err != nil {
		return err
	}
	return nil
}

func changeDirectory(path string) error {
	if err := os.Chdir(path); err != nil {
		return err
	}
	return nil
}

func main() {

	args := os.Args

	if args[1] == "changeDirectory" && len(args) == 3 {
		if err := changeDirectory(args[2]); err != nil {
			log.Fatal(err)
		}
	} else if args[1] == "createBlankFile" && len(args) == 3 {
		if err := createBlankFile(args[2]); err != nil {
			log.Fatal(err)
		} else {
			fmt.Printf("%s blank file created successfully", args[2])
		}
	} else if args[1] == "makeDirectory" && len(args) == 3 {
		if err := makeDirectory(args[2]); err != nil {
			log.Fatal(err)
		} else {
			fmt.Printf("%s directory created successfully", args[2])
		}
	} else if args[1] == "echo" && len(args) == 3 {
		if err := echo(args[2]); err != nil {
			log.Fatal(err)
		}
	} else if args[1] == "readDir" && len(args) == 3 {
		fmt.Println("Files updated in the last 24 hours: ")
		if err := recursiveReadDir(args[2]); err != nil {
			log.Fatal(err)
		}
	} else {
		log.Fatal("Invalid arguments provided. Please choose between changeDirectory, createBlankFile, makeDirectory, echo, and readDir.")
	}
}

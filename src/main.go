package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"
)

const hoursInDay = 24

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

func main() {

	args := os.Args
	// Verify that the correct number of parameters were passed
	if len(args) != 2 {
		log.Fatal("Invalid argument path provided")
	}

	path := args[1]
	// Check that the parameter is a valid path
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			log.Fatalf("ERROR -- could not find path: %s", path)
			return
		}
	}

	fmt.Println("path: ", path)
	fmt.Println("Files updated in the last 24 hours: ")
	if err := recursiveReadDir(path); err != nil {
		log.Fatal(err)
	}
}

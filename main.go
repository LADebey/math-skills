package main

import (
	"fmt"
	"os"
)

func main() {
	readFile()
}

func readFile() {
	if len(os.Args) < 2 {
		fmt.Println("Usage 1 argument go run main.go <argument>")
		return
	}

	filename := os.Args[1]
	data, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println("Erreur ", err)
		return
	}

	fmt.Println("Contenu du fichier: \n", string(data))

}

package utils

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func ReadInput(args []string) func(func(string) bool) {

	if len(args) < 2 {
		log.Fatal("Gimme a file. input.txt or whatever")
	}

	fname := args[1]
	fmt.Println("filename", fname)

	f, err := os.Open(fname)
	if err != nil {
		log.Fatal("couldn't read", err)
	}

	return func(yield func(string) bool) {

		scanner := bufio.NewScanner(f)

		for scanner.Scan() {
			line := scanner.Text()
			if !yield(line) {
				return
			}
		}
	}
}

func Atoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal("Could not convert to int", s)
	}
	return v
}

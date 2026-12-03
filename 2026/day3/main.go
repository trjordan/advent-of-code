package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type fmap []string

func countSquares(m []string) int {
	numRows := len(m)
	numCols := len(m[0])
	if numRows == 0 || numCols == 0 {
		log.Fatal("zero size map found", numRows, numCols)
	}

	numSquares := 0
	for r := range len(m) {
		for c := range len(m[0]) {
			if string(m[r][c]) != "#" {
				// no upper left
				continue
			}
			for w0 := range min(numRows-r, numCols-c) - 1 {
				w := w0 + 1
				if string(m[r+w][c]) != "#" {
					// no upper right
					continue
				}
				if string(m[r][c+w]) != "#" {
					// no lower left
					continue
				}
				if string(m[r+w][c+w]) != "#" {
					// no lower right
					continue
				}
				// Square!
				//fmt.Println("square!", r, c, w)
				numSquares += 1
			}
		}
	}
	return numSquares
}

func main() {

	if len(os.Args) < 2 {
		log.Fatal("Gimme a file. input.txt or whatever")
	}

	fname := os.Args[1]
	fmt.Println("filename", fname)

	f, err := os.Open(fname)
	if err != nil {
		log.Fatal("couldn't read", err)
	}

	scanner := bufio.NewScanner(f)

	maps := make([][]string, 0)
	curMap := make([]string, 0)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "---" {
			maps = append(maps, curMap)
			curMap = make([]string, 0)
		} else {
			curMap = append(curMap, line)
		}
	}
	// Maybe my input is inconsistent, who knows
	if len(curMap) > 0 {
		maps = append(maps, curMap)
	}

	fmt.Println("Found maps", len(maps))

	for _, m := range maps {
		num := countSquares(m)
		fmt.Println("Found squares", num)
	}
}

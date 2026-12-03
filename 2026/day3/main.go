package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Point struct {
	r int
	c int
}

func (p Point) isMarkedOn(m []string) bool {
	// validity first
	if p.r < 0 || p.r >= len(m) || p.c < 0 || p.c >= len(m) {
		return false
	}
	return string(m[p.r][p.c]) == "#"
}

func isSquare(m []string, p1 Point, p2 Point) bool {
	// p1 is top point (top-left if no angle)
	// p2 is right point (top-right if no angle)

	// Basics: are the points marked?
	if !p1.isMarkedOn(m) || !p2.isMarkedOn(m) {
		return false
	}
	// are the points different?
	if p1.r == p2.r && p1.c == p2.c {
		return false
	}
	// ordered as we assume?
	if p1.r > p2.r || p1.c >= p2.c {
		return false
	}

	dx := p2.c - p1.c
	dy := p2.r - p1.r

	p3 := Point{r: p2.r + dx, c: p2.c - dy}
	p4 := Point{r: p1.r + dx, c: p1.c - dy}
	//fmt.Println("trying", p1, p2, p3, p4, dx, dy)

	// p3 is bottom point (bottom-right if no angle)
	if !p3.isMarkedOn(m) {
		return false
	}
	// p4 is left point (bottom-left if not angle)
	if !p4.isMarkedOn(m) {
		return false
	}

	//fmt.Println("found", p1, p2, p3, p4, dx, dy)

	return true
}

func countSquares(m []string) int {
	numRows := len(m)
	numCols := len(m[0])
	if numRows == 0 || numCols == 0 {
		log.Fatal("zero size map found", numRows, numCols)
	}

	numSquares := 0
	for r1 := range len(m) {
		for c1 := range len(m[0]) {
			p1 := Point{r: r1, c: c1}

			// Iterate over all squares right and below
			for r2 := r1; r2 < numRows; r2++ {
				for c2 := c1; c2 < numCols; c2++ {
					p2 := Point{r: r2, c: c2}
					if isSquare(m, p1, p2) {
						numSquares += 1
					}
				}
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

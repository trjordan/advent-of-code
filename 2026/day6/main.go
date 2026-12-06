package main

import (
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/trjordan/advent-of-code/2026/utils"
)

func main() {
	pairs := [][]int{}
	for l := range utils.ReadInput(os.Args) {
		// Advent of text parsing day 6
		split1 := strings.Split(l, "-")
		start := utils.Atoi(split1[0])
		endStrs := strings.Split(split1[1], ",")
		for _, str := range endStrs {
			pairs = append(pairs, []int{start, utils.Atoi(str)})
		}
	}

	// Let's just try a big old map huh
	grid := map[int]([]int){}
	for _, pair := range pairs {
		start := pair[0]
		end := pair[1]
		lstStart := []int{}
		if len(grid[start]) > 0 {
			lstStart = append(lstStart, grid[start]...)
		}
		lstStart = append(lstStart, end)
		grid[start] = lstStart

		lstEnd := []int{}
		if len(grid[end]) > 0 {
			lstEnd = append(lstEnd, grid[end]...)
		}
		lstEnd = append(lstEnd, start)
		grid[end] = lstEnd
	}

	// Flood fill, ish?

	// Start by finding the corners, i.e. smallest # of connections
	byNumConn := map[int]int{}
	minNumConn := math.MaxInt
	for k, lst := range grid {
		byNumConn[k] = len(lst)
		if len(lst) < minNumConn {
			minNumConn = len(lst)
		}
	}
	seen := map[int]bool{}
	todo := []int{}
	for k, lst := range grid {
		if len(lst) == minNumConn {
			todo = append(todo, k)
			seen[k] = true
		}
	}

	// Then flood until there's just 1 left
	for len(todo) > 1 {
		k := todo[0]
		todo = todo[1:]
		for _, conn := range grid[k] {
			if seen[conn] {
				continue
			}
			seen[conn] = true
			todo = append(todo, conn)
		}
	}
	fmt.Println(todo)
}

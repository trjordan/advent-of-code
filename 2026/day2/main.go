package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

const waypoints = "roygbv"

func calcDistance(input string) int {
	curIdx := 0
	distance := 0
	for _, chr := range input {
		rawOffset := strings.IndexRune(waypoints, chr)
		step := (rawOffset + len(waypoints) - curIdx) % len(waypoints)
		// correct because 0 movement is actually a full cycle
		if step == 0 {
			step = 6
		}
		distance += step
		curIdx = rawOffset
		//fmt.Println(string(chr), curIdx, step)
	}
	return distance
}

func sortOptimally(input string) string {

	// I think this is just: sort into r->v->b->g->y->o, right?
	desiredOrder := "rvbgyo"
	inputRunes := []rune(input)
	slices.SortFunc(inputRunes,
		func(a, b rune) int {
			return strings.IndexRune(desiredOrder, a) - strings.IndexRune(desiredOrder, b)
		})
	return string(inputRunes)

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

	for scanner.Scan() {
		line := scanner.Text()
		distance := calcDistance(sortOptimally(line))
		fmt.Println("distance", distance)
	}
}

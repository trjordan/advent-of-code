package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type pairFreq struct {
	value int
	freq  int
}

func main() {

	fname := os.Args[1]
	fmt.Println("filename", fname)

	f, err := os.Open(fname)
	if err != nil {
		log.Fatal("couldn't read", err)
	}

	scanner := bufio.NewScanner(f)
	numFreq := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal("couldn't parse line", line)
		}
		numFreq[num] += 1
	}

	fmt.Println("hiya", len(numFreq))

	nums := make([]pairFreq, 0)
	for value, freq := range numFreq {
		nums = append(nums, pairFreq{value: value, freq: freq})
	}
	slices.SortFunc(nums,
		func(a, b pairFreq) int {
			return a.freq - b.freq
		})

	fmt.Println(nums)

	answer := 1
	for i := range 3 {
		answer *= nums[i].value
	}
	fmt.Println("answer", answer)
}

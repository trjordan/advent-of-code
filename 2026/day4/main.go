package main

import (
	"fmt"
	"os"
	"slices"

	"github.com/trjordan/advent-of-code/2026/utils"
)

type Barcode string

func minInstructions(b Barcode) int {
	// Start by assuming everything works
	validSeqLens := slices.Repeat([]bool{true}, len(b))

	// Brute force: for every letter, check if it could repeat at all frequencies
	for i0, chr := range b {
		if chr == '?' {
			continue
		}
		for seqLen := 1; seqLen < len(b); seqLen++ {
			// If we find a differing value at any frequency, mark as invalid
			for idx := i0 % seqLen; idx < len(b); idx += seqLen {
				if b[idx] != '?' && chr != rune(b[idx]) {
					//fmt.Println("found invalid", i0, string(chr), seqLen, idx, string(b[idx]))
					validSeqLens[seqLen] = false
				}
			}
		}
	}

	//fmt.Println("summary", validSeqLens)

	minLength := len(b)
	for i := len(validSeqLens) - 1; i > 0; i-- {
		if validSeqLens[i] {
			minLength = i
		}
	}

	return minLength
}

func main() {
	total := 0
	var bigBarCode Barcode
	for l := range utils.ReadInput(os.Args) {
		bcLen := minInstructions(Barcode(l))
		total += bcLen
		fmt.Println(l, bcLen)
		bigBarCode += Barcode(l)
	}
	fmt.Println("answer part 1", total)
	total2 := minInstructions(bigBarCode)
	fmt.Println("answer part 2", total2)

}

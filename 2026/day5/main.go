package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/trjordan/advent-of-code/2026/utils"
)

type State int

type OpType int

const (
	Append OpType = iota
	Mult
	Divide
	Replace
	Octal
	Bksp
	numOps
)

type Op struct {
	name  OpType
	label string
	apply func(State) State
}

func mkAppend(v int) Op {
	return Op{
		name:  Append,
		label: fmt.Sprintf("Append(%d)", v),
		apply: func(s State) State {
			newS, err := strconv.Atoi(strconv.Itoa(int(s)) + strconv.Itoa(v))
			if err != nil {
				log.Fatal("Couldn't convert in append", s, v, err)
			}
			return State(newS)
		},
	}
}

func mkMult(v int) Op {
	return Op{
		name:  Mult,
		label: fmt.Sprintf("Mult(%d)", v),
		apply: func(s State) State {
			return State(int(s) * v)
		},
	}
}

func mkDivide(v int) Op {
	return Op{
		name:  Divide,
		label: fmt.Sprintf("Divide(%d)", v),
		apply: func(s State) State {
			return State(int(s) / v)
		},
	}
}

func mkReplace(a int, b int) Op {
	return Op{
		name:  Replace,
		label: fmt.Sprintf("Replace(%d, %d)", a, b),
		apply: func(s State) State {
			stringS := strconv.Itoa(int(s))
			newStringS := strings.ReplaceAll(stringS, strconv.Itoa(a), strconv.Itoa(b))
			newS, err := strconv.Atoi(newStringS)
			if err != nil {
				log.Fatal("Couldn't convert in replace", newStringS, a, b, err)
			}
			return State(newS)
		},
	}
}

func mkOctal() Op {
	return Op{
		name:  Octal,
		label: "Octal",
		apply: func(s State) State {
			stringS := fmt.Sprintf("%o", int(s))
			newS, err := strconv.Atoi(stringS)
			if err != nil {
				log.Fatal("Couldn't convert in octal", newS, err)
			}
			return State(newS)
		},
	}
}

func mkBksp() Op {
	return Op{
		name:  Bksp,
		label: "Bksp",
		apply: func(s State) State {
			stringS := strconv.Itoa(int(s))
			if len(stringS) == 1 {
				return State(0)
			}
			shortS := stringS[:len(stringS)-1]
			newS, err := strconv.Atoi(shortS)
			if err != nil {
				log.Fatal("Couldn't convert in Bksp", newS, err)
			}
			return State(newS)
		},
	}
}

func parseOp(s string) Op {
	matches := regexp.MustCompile(`\[(\d+)\]`).FindStringSubmatch(s)
	if len(matches) > 0 {
		v, err := strconv.Atoi(matches[1])
		if err != nil {
			log.Fatal("Couldn't parse append value ", matches)
		}
		return mkAppend(v)
	}

	matches = regexp.MustCompile(`\[\*(\d+)\]`).FindStringSubmatch(s)
	if len(matches) > 0 {
		v, err := strconv.Atoi(matches[1])
		if err != nil {
			log.Fatal("Couldn't parse mult value ", matches)
		}
		return mkMult(v)
	}

	matches = regexp.MustCompile(`\[/(\d+)\]`).FindStringSubmatch(s)
	if len(matches) > 0 {
		v, err := strconv.Atoi(matches[1])
		if err != nil {
			log.Fatal("Couldn't parse divide value ", matches)
		}
		return mkDivide(v)
	}

	matches = regexp.MustCompile(`\[(\d+)->(\d+)\]`).FindStringSubmatch(s)
	if len(matches) > 0 {
		v1, err := strconv.Atoi(matches[1])
		if err != nil {
			log.Fatal("Couldn't parse replace value 1 ", matches)
		}
		v2, err := strconv.Atoi(matches[2])
		if err != nil {
			log.Fatal("Couldn't parse replace value 2 ", matches)
		}
		return mkReplace(v1, v2)
	}

	if s == "[oct]" {
		return mkOctal()
	}

	if s == "[bksp]" {
		return mkBksp()
	}

	log.Fatal("Couldn't parse at all", s)
	return Op{}
}

type item struct {
	state State
	ops   []Op
}

func main() {
	ops := []Op{}
	for l := range utils.ReadInput(os.Args) {
		fmt.Println(l)
		ops = append(ops, parseOp(l))
	}

	// We start with 0 on the microwave
	// Both as seen value and start of exploration queue
	states := make(map[State]bool)
	states[0] = true
	// todo is a queue where only the final item in the ops is unapplied
	todo := []item{}
	for _, op := range ops {
		todo = append(todo, item{State(0), []Op{op}})
	}

	// Then run all ops on it, pruning as we can
	for len(todo) > 0 {
		// pop the item we're working on
		s := todo[0].state
		opList := todo[0].ops
		todo = todo[1:]

		// Calculate the newest state
		newState := opList[len(opList)-1].apply(s)

		// If we've seen this already, great! Prune.
		// Otherwise, mark seen
		if states[newState] {
			continue
		}

		// (Pt 1) If this would create 4 ops, prune
		// if len(opList) >= 3 {
		// 	continue
		// }

		// (Pt 2) If this answer is >4 digits, prune.
		strNewState := strconv.Itoa(int(newState))
		if len(strNewState) > 4 {
			continue
		}

		states[newState] = true

		// Otherwise, mark and queue more work
		for _, op := range ops {
			newOpList := []Op{}
			newOpList = append(newOpList, opList...)
			newOpList = append(newOpList, op)
			todo = append(todo, item{newState, newOpList})
		}

	}

	//fmt.Println(states)
	answer := 0
	for k, _ := range states {
		answer += int(k)
	}
	fmt.Println("answer", answer)

}

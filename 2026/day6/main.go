package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/trjordan/advent-of-code/2026/utils"
	"gonum.org/v1/gonum/mat"
)

type Grid map[int][]int

type Point struct {
	row float64
	col float64
	k   int
}

func (grid Grid) findCorners() []int {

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
	return todo
}

func (grid Grid) orientGrid() map[int]Point {
	// Returns a grid, arbitrarily oriented

	// Pick a corner, then pick an edge
	// This will be top left -> left edge
	corner := grid.findCorners()[0]
	edge := grid[corner][0]

	// Find the whole left edge, to seed the queue
	todo := []int{corner, edge}
	seen := map[int]bool{}
	seen[corner] = true
	seen[edge] = true
	for cur := edge; ; {
		next := 0 // pretty sure this is a safe sentinel
		for _, c := range grid[cur] {
			if !seen[c] && len(grid[c]) < 4 {
				next = c
				todo = append(todo, c)
				seen[c] = true
			}
		}
		if next == 0 {
			log.Fatal("We have misunderstood something")
		}
		if len(grid[next]) == 2 || next == 0 {
			break
		}
		cur = next
	}

	// Build each column
	points := map[int]Point{}
	for col := range grid.len() {
		// Assign what we've got, marking seen as we go
		for row, t := range todo {
			points[t] = Point{
				row: float64(row),
				col: float64(col),
				k:   t,
			}
			seen[t] = true
		}

		// Mark the unseen adjacencies in the next col for work
		nextTodo := []int{}
		for _, t := range todo {

			for _, c := range grid[t] {
				if !seen[c] {
					nextTodo = append(nextTodo, c)
				}
			}
		}
		todo = nextTodo
	}

	printPoints(points)

	return points
}

func (grid Grid) len() int {
	return int(math.Sqrt(float64(len(grid))))
}

func printPoints(points map[int]Point) {
	l := int(math.Sqrt(float64(len(points))))
	values := make([][]int, l)
	for r := range values {
		values[r] = make([]int, l)
	}
	for _, p := range points {
		values[int(math.Round(p.row))][int(math.Round(p.col))] = p.k
	}
	for r := range l {
		for c := range l {
			fmt.Printf("%8d", values[r][c])
		}
		fmt.Printf("\n")
	}
}

func project(points map[int]Point, p Point, m mat.Matrix) Point {
	goal := points[p.k]
	l, _ := m.Dims()
	v := mat.NewDense(1, l, []float64{float64(goal.row), float64(goal.col), 1})
	ans := mat.NewDense(1, l, nil)
	ans.Mul(v, m)
	// Let's round here, since this is advent of code and all the answers are pretty
	return Point{
		row: math.Round(ans.At(0, 0)),
		col: math.Round(ans.At(0, 1)),
		k:   p.k,
	}
}

func part1(grid Grid) {
	// Flood fill, ish? Part 1

	// Start by finding the corners, i.e. smallest # of connections
	todo := grid.findCorners()
	seen := map[int]bool{}
	for _, t := range todo {
		seen[t] = true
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

	// That's the answer!
	fmt.Println("part 1 answer", todo[0])
}

func part2(grid Grid) {

	// Build a grid, then lock to the given coords. Part 2
	points := grid.orientGrid()

	// Let's MATRIX MATH
	// We want to find W, such that P1 x W = P2
	var l1, l2, l3 Point
	var lk int

	// I am annoyed this puzzle has secondary input
	if strings.HasSuffix(os.Args[1], "baby-input.txt") {
		l1 = Point{
			row: 11,
			col: 20,
			k:   1,
		}
		l2 = Point{
			row: 10,
			col: 22,
			k:   2,
		}
		l3 = Point{
			row: 12,
			col: 20,
			k:   3,
		}
		lk = 7
	} else if strings.HasSuffix(os.Args[1], "input.txt") {
		l1 = Point{
			row: 47,
			col: 30,
			k:   1,
		}
		l2 = Point{
			row: 29,
			col: 59,
			k:   2,
		}
		l3 = Point{
			row: 56,
			col: 35,
			k:   3,
		}
		lk = 2026
	} else {
		log.Fatal("No known coords for this input file")
	}

	// Lay this out as as system of equations
	p1 := mat.NewDense(3, 3, []float64{
		points[1].row, points[1].col, 1,
		points[2].row, points[2].col, 1,
		points[3].row, points[3].col, 1,
	})
	p2 := mat.NewDense(3, 3, []float64{
		l1.row, l1.col, 1,
		l2.row, l2.col, 1,
		l3.row, l3.col, 1,
	})

	ferr := mat.Formatted(p1, mat.Prefix("    "), mat.Squeeze())
	fmt.Printf("p1 = %.1f\n", ferr)
	ferr = mat.Formatted(p2, mat.Prefix("    "), mat.Squeeze())
	fmt.Printf("p2 = %.1f\n", ferr)

	// Solve!
	w := mat.NewDense(3, 3, nil)
	err := w.Solve(p1, p2)
	if err != nil {
		log.Fatal("bad solve, maybe collinear, I dunno", err)
	}
	fx := mat.Formatted(w, mat.Prefix("    "), mat.Squeeze())
	fmt.Printf("m = %.1f\n", fx)

	fmt.Println("check 1", points[1], project(points, points[1], w))
	fmt.Println("check 2", points[2], project(points, points[2], w))
	fmt.Println("check 3", points[3], project(points, points[3], w))
	fmt.Println("answer", points[lk], project(points, points[lk], w))

}

func main() {
	pairs := [][]int{}
	for l := range utils.ReadInput(os.Args) {
		// Advent of text parsing day 6
		split1 := strings.Split(l, "-")
		start := utils.Atoi(split1[0])
		endStrs := strings.SplitSeq(split1[1], ",")
		for str := range endStrs {
			pairs = append(pairs, []int{start, utils.Atoi(str)})
		}
	}

	// Let's just try a big old map huh
	grid := Grid{}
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

	part1(grid)
	part2(grid)
}

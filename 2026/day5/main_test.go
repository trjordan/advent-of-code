package main

import "testing"

func TestApply(t *testing.T) {

	cases := [][]int{
		{1, 0, 1},
		{1, 2, 21},
		{0, 2, 20},
		{3, 25, 253},
		{0, 0, 0},
	}

	for _, c := range cases {
		f := mkAppend(c[0])

		result := f.apply(State(c[1]))
		expected := State(c[2])
		if result != expected {
			t.Errorf("Append%d(0) = %d; want %d", c[0], result, expected)
		}
	}
}

func TestMult(t *testing.T) {

	cases := [][]int{
		{3, 0, 0},
		{0, 2, 0},
		{9, 2, 18},
		{5, 22, 110},
	}

	for _, c := range cases {
		f := mkMult(c[0])

		result := f.apply(State(c[1]))
		expected := State(c[2])
		if result != expected {
			t.Errorf("Mult%d(0) = %d; want %d", c[0], result, expected)
		}
	}
}

func TestDivide(t *testing.T) {

	cases := [][]int{
		{3, 1, 0},
		{1, 2, 2},
		{2, 9, 4},
		{5, 22, 4},
	}

	for _, c := range cases {
		f := mkDivide(c[0])

		result := f.apply(State(c[1]))
		expected := State(c[2])
		if result != expected {
			t.Errorf("Mult%d(0) = %d; want %d", c[0], result, expected)
		}
	}
}

func TestReplace(t *testing.T) {

	cases := [][]int{
		{3, 5, 0, 0},
		{1, 5, 2, 2},
		{2, 3, 2, 3},
		{2, 5, 22, 55},
		{23, 45, 23723, 45745},
	}

	for _, c := range cases {
		f := mkReplace(c[0], c[1])

		result := f.apply(State(c[2]))
		expected := State(c[3])
		if result != expected {
			t.Errorf("Mult%d(0) = %d; want %d", c[0], result, expected)
		}
	}
}

func TestOctal(t *testing.T) {

	cases := [][]int{
		{0, 0},
		{1, 1},
		{123, 173},
		{173, 255},
	}

	for _, c := range cases {
		f := mkOctal()

		result := f.apply(State(c[0]))
		expected := State(c[1])
		if result != expected {
			t.Errorf("Mult%d(0) = %d; want %d", c[0], result, expected)
		}
	}
}

func TestMkBksp(t *testing.T) {

	cases := [][]int{
		{0, 0},
		{1, 0},
		{123, 12},
		{173, 17},
	}

	for _, c := range cases {
		f := mkBksp()

		result := f.apply(State(c[0]))
		expected := State(c[1])
		if result != expected {
			t.Errorf("Mult%d(0) = %d; want %d", c[0], result, expected)
		}
	}
}

func TestParseOp(t *testing.T) {
	op := parseOp("[99]")
	if op.name != Append {
		t.Errorf("parseOp([99]) produced %d; want %d", op.name, Append)
	}

	op = parseOp("[*99]")
	if op.name != Mult {
		t.Errorf("parseOp([*99]) produced %d; want %d", op.name, Mult)
	}

	op = parseOp("[/99]")
	if op.name != Divide {
		t.Errorf("parseOp([/99]) produced %d; want %d", op.name, Divide)
	}

	op = parseOp("[99->55]")
	if op.name != Replace {
		t.Errorf("parseOp([99->55]) produced %d; want %d", op.name, Replace)
	}

	op = parseOp("[oct]")
	if op.name != Octal {
		t.Errorf("parseOp([oct]) produced %d; want %d", op.name, Octal)
	}

	op = parseOp("[bksp]")
	if op.name != Bksp {
		t.Errorf("parseOp([bksp]) produced %d; want %d", op.name, Bksp)
	}

}

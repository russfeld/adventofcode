package problem01

import (
	"bufio"
	"log"
	"os"
	"strconv"
	"testing"
)

// Package-level variable prevents compiler optimizations from eliminating the call
var result int

func ReadAnswers(path string) []int {
	// open file
	file, err := os.Open(path)

	// check file error
	if err != nil {
		log.Fatal(err)
	}

	// schedule file close
	defer file.Close()

	// create scanner
	scanner := bufio.NewScanner(file)

	// create output
	var result []int

	// loop through file
	for scanner.Scan() {
		// read line
		line := scanner.Text()
		// convert
		num, err := strconv.Atoi(line)
		// check error
		if err != nil {
			log.Fatal(err)
		}
		// append
		result = append(result, num)
	}

	// check for errors
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return result
}

func TestProblem01a(t *testing.T) {
	expected := ReadAnswers("../outputs/01.txt")
	example := Problem01a("../inputs/01e.txt")
	actual := Problem01a("../inputs/01.txt")

	if example != expected[0] {
		t.Errorf("Problem01a Example = %d, want %d", actual, expected[0])
	}

	if actual != expected[1] {
		t.Errorf("Problem01a Actual = %d, want %d", actual, expected[1])
	}
}

func BenchmarkProblem01a(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem01a("../inputs/01.txt")
	}

	result = r
}

func TestProblem01b(t *testing.T) {
	expected := ReadAnswers("../outputs/01.txt")
	example := Problem01b("../inputs/01e.txt")
	actual := Problem01b("../inputs/01.txt")

	if example != expected[2] {
		t.Errorf("Problem01b Example = %d, want %d", actual, expected[2])
	}

	if actual != expected[3] {
		t.Errorf("Problem01b Actual = %d, want %d", actual, expected[3])
	}
}

func BenchmarkProblem01b(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem01b("../inputs/01.txt")
	}

	result = r
}

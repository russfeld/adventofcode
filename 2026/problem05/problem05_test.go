package problem05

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

func TestProblem05a(t *testing.T) {
	expected := ReadAnswers("../outputs/05.txt")
	example := Problem05a("../inputs/05e.txt")
	actual := Problem05a("../inputs/05.txt")

	if example != expected[0] {
		t.Errorf("Problem05a Example = %d, want %d", example, expected[0])
	}

	if actual != expected[1] {
		t.Errorf("Problem05a Actual = %d, want %d", actual, expected[1])
	}
}

func BenchmarkProblem05a(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem05a("../inputs/05e.txt")
	}

	result = r
}

func TestProblem05b(t *testing.T) {
	expected := ReadAnswers("../outputs/05.txt")
	example := Problem05b("../inputs/05e.txt")
	actual := Problem05b("../inputs/05.txt")

	if example != expected[2] {
		t.Errorf("Problem05b Example = %d, want %d", example, expected[2])
	}

	if actual != expected[3] {
		t.Errorf("Problem05b Actual = %d, want %d", actual, expected[3])
	}
}

func BenchmarkProblem05b(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem05b("../inputs/05.txt")
	}

	result = r
}

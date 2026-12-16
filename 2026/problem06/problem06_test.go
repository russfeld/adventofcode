package problem06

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

func TestProblem06a(t *testing.T) {
	expected := ReadAnswers("../outputs/06.txt")
	example := Problem06a("../inputs/06e.txt")
	actual := Problem06a("../inputs/06.txt")

	if example != expected[0] {
		t.Errorf("Problem06a Example = %d, want %d", example, expected[0])
	}

	if actual != expected[1] {
		t.Errorf("Problem06a Actual = %d, want %d", actual, expected[1])
	}
}

func BenchmarkProblem06a(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem06a("../inputs/06e.txt")
	}

	result = r
}

func TestProblem06b(t *testing.T) {
	expected := ReadAnswers("../outputs/06.txt")
	example := Problem06b("../inputs/06e.txt")
	actual := Problem06b("../inputs/06.txt")

	if example != expected[2] {
		t.Errorf("Problem06b Example = %d, want %d", example, expected[2])
	}

	if actual != expected[3] {
		t.Errorf("Problem06b Actual = %d, want %d", actual, expected[3])
	}
}

func BenchmarkProblem06b(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem06b("../inputs/06.txt")
	}

	result = r
}

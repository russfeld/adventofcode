package problem03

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

func TestProblem03a(t *testing.T) {
	expected := ReadAnswers("../outputs/03.txt")
	example := Problem03a("../inputs/03e.txt")
	actual := Problem03a("../inputs/03.txt")

	if example != expected[0] {
		t.Errorf("Problem03a Example = %d, want %d", example, expected[0])
	}

	if actual != expected[1] {
		t.Errorf("Problem03a Actual = %d, want %d", actual, expected[1])
	}
}

func BenchmarkProblem03a(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem03a("../inputs/03.txt")
	}

	result = r
}

func TestProblem03b(t *testing.T) {
	expected := ReadAnswers("../outputs/03.txt")
	example := Problem03b("../inputs/03e.txt")
	actual := Problem03b("../inputs/03.txt")

	if example != expected[2] {
		t.Errorf("Problem03b Example = %d, want %d", example, expected[2])
	}

	if actual != expected[3] {
		t.Errorf("Problem03b Actual = %d, want %d", actual, expected[3])
	}
}

func BenchmarkProblem03b(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem03b("../inputs/03.txt")
	}

	result = r
}

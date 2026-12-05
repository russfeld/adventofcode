package problem00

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

func TestProblem00a(t *testing.T) {
	expected := ReadAnswers("../outputs/00.txt")
	example := Problem00a("../inputs/00e.txt")
	actual := Problem00a("../inputs/00.txt")

	if example != expected[0] {
		t.Errorf("Problem00a Example = %d, want %d", actual, expected[0])
	}

	if actual != expected[1] {
		t.Errorf("Problem00a Actual = %d, want %d", actual, expected[1])
	}
}

func BenchmarkProblem00a(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem00a("../inputs/00.txt")
	}

	result = r
}

func TestProblem00b(t *testing.T) {
	expected := ReadAnswers("../outputs/00.txt")
	example := Problem00b("../inputs/00e.txt")
	actual := Problem00b("../inputs/00.txt")

	if example != expected[2] {
		t.Errorf("Problem00b Example = %d, want %d", actual, expected[2])
	}

	if actual != expected[3] {
		t.Errorf("Problem00b Actual = %d, want %d", actual, expected[3])
	}
}

func BenchmarkProblem00b(b *testing.B) {
	// result
	var r int

	for b.Loop() {
		r = Problem00b("../inputs/00.txt")
	}

	result = r
}

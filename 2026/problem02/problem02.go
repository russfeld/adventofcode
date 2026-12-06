package problem02

import (
	"cmp"     // comparators
	"fmt"     // formatted output
	"log"     // logging
	"os"      // core OS functions
	"slices"  // slice functions
	"strings" // string functions
)

func main() {
	fmt.Println("Example Inputs")
	fmt.Println(Problem02a("inputs/02e.txt"))
	fmt.Println(Problem02b("inputs/02e.txt"))

	fmt.Println("Real Inputs")
	fmt.Println(Problem02a("inputs/02.txt"))
	fmt.Println(Problem02b("inputs/02.txt"))

}

func Problem02a(path string) int {
	// Read the entire file into a byte slice
	content, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimSpace(string(content))

	// Build a distance map
	distance := make(map[string]int)
	for i, c := range "roygbv" {
		for i2, c2 := range "roygbv" {
			if i2 <= i {
				distance[string(c)+string(c2)] = i2 + 6 - i
			} else {
				distance[string(c)+string(c2)] = i2 - i
			}
		}
	}

	// Append an initial "r" to the input
	input = "r" + input

	// Iterate through input
	steps := 0

	// fmt.Println(input)

	for i := range len(input) - 1 {
		gap := string(input[i]) + string(input[i+1])
		step := distance[gap]
		// fmt.Printf("%s add steps %d\n", gap, step)
		steps += step
	}

	// fmt.Println(steps)

	return steps
}

func Problem02b(path string) int {
	// Read the entire file into a byte slice
	content, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimSpace(string(content))

	// Build a distance map
	distance := make(map[string]int)
	for i, c := range "roygbv" {
		for i2, c2 := range "roygbv" {
			if i2 <= i {
				distance[string(c)+string(c2)] = i2 + 6 - i
			} else {
				distance[string(c)+string(c2)] = i2 - i
			}
		}
	}

	// Sort the input
	r := []rune(input)
	slices.SortFunc(r, func(a, b rune) int {
		desired := "rvbgyo"
		a_val := strings.Index(desired, string(a))
		b_val := strings.Index(desired, string(b))
		return cmp.Compare(a_val, b_val)
	})

	// Append an initial "r" to the input
	sorted_input := "r" + string(r)

	// fmt.Println(sorted_input)

	// Iterate through input
	steps := 0

	// fmt.Println(input)

	for i := range len(sorted_input) - 1 {
		gap := string(sorted_input[i]) + string(sorted_input[i+1])
		step := distance[gap]
		// fmt.Printf("%s add steps %d\n", gap, step)
		steps += step
	}

	// fmt.Println(steps)

	return steps
}

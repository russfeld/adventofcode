package problem01

import (
	"bufio"   // buffered IO
	"cmp"     // comparators
	"fmt"     // formatted output
	"log"     // logging
	"maps"    // map functions
	"os"      // core OS functions
	"slices"  // slice functions
	"strconv" // string conversions
)

func main() {
	fmt.Println("Example Inputs")
	fmt.Println(Problem01a("inputs/01e.txt"))
	fmt.Println(Problem01b("inputs/01e.txt"))

	fmt.Println("Real Inputs")
	fmt.Println(Problem01a("inputs/01.txt"))
	fmt.Println(Problem01b("inputs/01.txt"))

}

func Problem01a(path string) int {
	lines := readLines(path)

	values := make(map[int]int)

	for _, line := range lines {
		value, err := strconv.Atoi(line)

		if err != nil {
			log.Fatal(err)
		}

		count, exists := values[value]

		if !exists {
			values[value] = 1
		} else {
			values[value] = count + 1
		}
	}

	// sort based on values
	sortedKeys := slices.SortedFunc(maps.Keys(values), func(a, b int) int {
		return cmp.Compare(values[b], values[a])
	})

	// fmt.Println(sortedKeys)
	// fmt.Println(values)

	answer := sortedKeys[0] * sortedKeys[1] * sortedKeys[2]

	return answer
}

func Problem01b(path string) int {
	lines := readLines(path)

	values := make(map[int]int)

	for _, line := range lines {
		value, err := strconv.Atoi(line)

		if err != nil {
			log.Fatal(err)
		}

		count, exists := values[value]

		if !exists {
			values[value] = 1
		} else {
			values[value] = count + 1
		}
	}

	// sort based on values
	sortedKeys := slices.SortedFunc(maps.Keys(values), func(a, b int) int {
		return cmp.Compare(values[a], values[b])
	})

	// fmt.Println(sortedKeys)
	// fmt.Println(values)

	answer := sortedKeys[0] * sortedKeys[1] * sortedKeys[2]

	return answer
}

// Utility function to read files
func readLines(path string) []string {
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
	var result []string

	// loop through file
	for scanner.Scan() {
		// read line
		line := scanner.Text()
		// append
		result = append(result, line)
	}

	// check for errors
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return result
}

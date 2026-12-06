package problem03

import (
	// comparators
	"bufio"
	"fmt" // formatted output
	"log" // logging
	"os"  // core OS functions

	// slice functions
	"strings" // string functions
)

func main() {
	fmt.Println("Example Inputs")
	fmt.Println(Problem03a("inputs/03e.txt"))
	fmt.Println(Problem03b("inputs/03e.txt"))

	fmt.Println("Real Inputs")
	fmt.Println(Problem03a("inputs/03.txt"))
	fmt.Println(Problem03b("inputs/03.txt"))

}

func Problem03a(path string) int {
	lines := readLines(path)

	count := 0

	// loop through points
	for i, line := range lines {
		for j, c := range line {
			// starting corner found
			if c == '#' {
				// loop through ending points
				for k := i + 1; k < len(lines); k++ {
					for l := j + 1; l < len(line); l++ {
						if (k-i == l-j) && lines[k][l] == '#' {
							// diagonal found, check corners
							if lines[i][l] == '#' && lines[k][j] == '#' {
								fmt.Printf("%d,%d to %d,%d\n", i, j, k, l)
								count++
							}
						}
					}
				}
			}
		}
	}

	return count
}

func Problem03b(path string) int {
	lines := readLines(path)

	count := 0

	// loop through points
	for i, line := range lines {
		for j, c := range line {
			// starting corner found
			if c == '#' {
				// loop through ending points
				for k := i + 1; k < len(lines); k++ {
					for l := j + 1; l < len(line); l++ {
						if lines[k][l] == '#' {
							// diagonal found, check corners
							if lines[i][l] == '#' && lines[k][j] == '#' {
								fmt.Printf("%d,%d to %d,%d\n", i, j, k, l)
								count++
							}
						}
					}
				}
			}
		}
	}

	return count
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
		line := strings.TrimSpace(scanner.Text())
		// append
		result = append(result, line)
	}

	// check for errors
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return result
}

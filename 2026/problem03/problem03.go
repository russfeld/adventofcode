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
								//fmt.Printf("%d,%d to %d,%d\n", i, j, k, l)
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

func checkSquare(lines []string, x int, y int) bool {
	if 0 <= x && x < len(lines) {
		if 0 <= y && y < len(lines[0]) {
			if lines[x][y] == '#' {
				return true
			}
		}
	}
	return false
}

func Problem03b(path string) int {
	lines := readLines(path)

	count := 0

	// loop through points
	for i, line := range lines {
		for j, c := range line {
			// starting corner found
			if c == '#' {
				// loop through possible deltas
				for x_delta := 0; i+x_delta < len(lines); x_delta++ {
					for y_delta := 1; j+y_delta < len(line); y_delta++ {
						// fmt.Printf("At %d,%d, checking %d,%d\n", i, j, x_delta, y_delta)
						// fmt.Printf("%d,%d %t %d,%d %t %d,%d %t %d,%d %t\n",
						// 	i, j, checkSquare(lines, i, j),
						// 	i+x_delta, j+y_delta, checkSquare(lines, i+x_delta, j+y_delta),
						// 	i+x_delta+y_delta, j+y_delta-x_delta, checkSquare(lines, i+x_delta+y_delta, j+y_delta-x_delta),
						// 	i+y_delta, j-x_delta, checkSquare(lines, i+y_delta, j-x_delta))
						if checkSquare(lines, i+x_delta, j+y_delta) &&
							checkSquare(lines, i+x_delta+y_delta, j+y_delta-x_delta) &&
							checkSquare(lines, i+y_delta, j-x_delta) {
							// fmt.Printf("%d,%d, %d,%d, %d,%d, %d,%d\n",
							// 	i, j,
							// 	i+x_delta, j+y_delta,
							// 	i+x_delta+y_delta, j+y_delta-x_delta,
							// 	i+y_delta, j-x_delta)
							count++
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

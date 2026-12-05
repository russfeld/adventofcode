package problem00

import (
	"bufio" // buffered IO
	"fmt"   // formatted output
	"log"   // logging
	"os"    // core OS functions
)

func main() {
	fmt.Println("Example Inputs")
	fmt.Println(Problem00a("inputs/00e.txt"))
	fmt.Println(Problem00b("inputs/00e.txt"))

	fmt.Println("Real Inputs")
	fmt.Println(Problem00a("inputs/00.txt"))
	fmt.Println(Problem00b("inputs/00.txt"))

}

func Problem00a(path string) int {
	lines := readLines(path)

	result := 0

	for _, line := range lines {
		fmt.Println(line)
		result++
	}

	return result
}

func Problem00b(path string) int {
	lines := readLines(path)

	result := 0

	for _, line := range lines {
		fmt.Println(line)
		result++
	}

	return result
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

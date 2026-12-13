package problem04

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
	fmt.Println(Problem04a("inputs/04e.txt"))
	fmt.Println(Problem04b("inputs/04e.txt"))

	fmt.Println("Real Inputs")
	fmt.Println(Problem04a("inputs/04.txt"))
	fmt.Println(Problem04b("inputs/04.txt"))

}

func quick_check(line string) int {
	item := '_'

	for _, c := range line {
		if c != '?' {
			if item != '_' && item != c {
				return 0
			}
			item = c
		}
	}
	return 1
}

func replaceByteAtIndex(str string, replacement byte, index int) string {
	bytes := []byte(str)
	if index >= 0 && index < len(bytes) {
		bytes[index] = replacement
	}
	return string(bytes)
}

// 7267 too low
func Problem04a(path string) int {
	lines := readLines(path)

	count := 0

	for _, line := range lines {
		// fmt.Printf("Checking %s ", line)
		// quick check to see if all ? or single rune
		qc := quick_check(line)
		if qc > 0 {
			count += qc
			// fmt.Printf("Quick Check! 1\n")
		} else {
			// starting with length 2, try all "folds" of the code and see what works
			found := false
			for i := 2; i <= len(line); i++ {
				answer := strings.Repeat("?", i)
				works := true
				for j := 0; j < len(line); j++ {
					if answer[j%i] != '?' && line[j] != '?' && line[j] != answer[j%i] {
						// fmt.Printf("Violated at length %d index %d %s", i, j, answer)
						works = false
						break
					}
					if answer[j%i] == '?' && line[j] != '?' {
						//answer[j%i] = line[j]
						answer = replaceByteAtIndex(answer, line[j], j%i)
					}
				}
				if works {
					// fmt.Printf("Found %s %d\n", answer, i)
					count += i
					found = true
					break
				}
			}
			if !found {
				fmt.Printf("ERROR! %s failed", line)
			}
		}

	}

	return count
}

func Problem04b(path string) int {
	lines := readLines(path)

	line := strings.Join(lines, "")

	count := 0

	// starting with length 2, try all "folds" of the code and see what works
	found := false
	for i := 2; i <= len(line); i++ {
		answer := strings.Repeat("?", i)
		works := true
		for j := 0; j < len(line); j++ {
			if answer[j%i] != '?' && line[j] != '?' && line[j] != answer[j%i] {
				// fmt.Printf("Violated at length %d index %d %s", i, j, answer)
				works = false
				break
			}
			if answer[j%i] == '?' && line[j] != '?' {
				//answer[j%i] = line[j]
				answer = replaceByteAtIndex(answer, line[j], j%i)
			}
		}
		if works {
			// fmt.Printf("Found %s %d\n", answer, i)
			count += i
			found = true
			break
		}
	}
	if !found {
		fmt.Printf("ERROR! %s failed", line)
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

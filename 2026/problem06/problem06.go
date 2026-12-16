package problem06

import (
	// comparators
	"bufio"
	"cmp"
	"fmt" // formatted output
	"log" // logging
	"math"
	"os" // core OS functions
	"strconv"

	"slices" // slice functions
	// string conversions
	"maps"    // map functions
	"strings" // string functions
)

func main() {
	fmt.Println("Example Inputs")
	fmt.Println(Problem06a("inputs/06e.txt"))
	fmt.Println(Problem06b("inputs/06e.txt"))

	fmt.Println("Real Inputs")
	fmt.Println(Problem06a("inputs/06.txt"))
	fmt.Println(Problem06b("inputs/06.txt"))

}

func Problem06a(path string) int {
	lines := readLines(path)

	connections := make(map[int][]int)

	for _, line := range lines {
		splits := strings.Split(line, "-")
		links := strings.Split(splits[1], ",")
		val, err := strconv.Atoi(splits[0])
		if err != nil {
			log.Fatal(err)
		}
		for _, link := range links {
			val2, err2 := strconv.Atoi(link)
			if err2 != nil {
				log.Fatal(err)
			}
			connections[val] = append(connections[val], val2)
			connections[val2] = append(connections[val2], val)
		}
	}

	// fmt.Println(connections)

	for len(connections) != 1 {
		// Sort keys by their corresponding map values (ascending)
		keys := slices.SortedFunc(maps.Keys(connections), func(a, b int) int {
			return cmp.Compare(len(connections[a]), len(connections[b]))
		})

		num_remove := int(math.Sqrt(float64(len(connections))))
		num_remove = (num_remove * 4) - 4

		for i, key := range keys {
			if i == num_remove {
				break
			}
			for _, link := range connections[key] {
				connections[link] = slices.DeleteFunc(connections[link], func(val int) bool {
					return val == key
				})
				// should never be needed
				// if len(connections[link]) == 0 {
				// 	delete(connections, link)
				// }
			}
			delete(connections, key)
			// fmt.Println(connections)
		}

	}

	return slices.Collect(maps.Keys(connections))[0]
}

func Problem06b(path string) int {
	lines := readLines(path)

	return len(lines)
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

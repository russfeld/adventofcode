package problem05

import (
	// comparators
	"bufio"
	"fmt" // formatted output
	"log" // logging
	"maps"
	"os" // core OS functions

	"slices"  // slice functions
	"strconv" // string conversions
	"strings" // string functions
	// map functions
)

func main() {
	fmt.Println("Example Inputs")
	fmt.Println(Problem05a("inputs/05e.txt"))
	fmt.Println(Problem05b("inputs/05e.txt"))

	fmt.Println("Real Inputs")
	fmt.Println(Problem05a("inputs/05.txt"))
	fmt.Println(Problem05b("inputs/05.txt"))

}

func applyButton(button string, value int) int {
	if button == "bksp" {
		return value / 10
	}
	if button == "oct" {
		ret, err := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		if err != nil {
			log.Fatal(err)
		}
		return ret
	}
	// A->B
	if strings.Contains(button, "->") {
		old := button[0:1]
		new := button[3:]
		str_value := strconv.Itoa(value)
		ret, err := strconv.Atoi(strings.ReplaceAll(str_value, old, new))
		if err != nil {
			log.Fatal(err)
		}
		return ret
	}
	// /A
	if button[0] == '/' {
		divisor, err := strconv.Atoi(button[1:])
		if err != nil {
			log.Fatal(err)
		}
		return value / divisor
	}
	// *A
	if button[0] == '*' {
		multiplier, err := strconv.Atoi(button[1:])
		if err != nil {
			log.Fatal(err)
		}
		return value * multiplier
	}
	digit, err := strconv.Atoi(button)
	if err != nil {
		log.Fatal(err)
	}
	return value*10 + digit
}

func Problem05a(path string) int {
	lines := readLines(path)
	buttons := strings.Split(lines[0], " ")
	for i := 0; i < len(buttons); i++ {
		buttons[i] = buttons[i][1 : len(buttons[i])-1]
	}

	//fmt.Println(buttons)

	// Initialize a set of ints
	set := make(map[int]struct{})

	set[0] = struct{}{}

	for i := 0; i < 3; i++ {
		// gotta collect the slice if mutating
		keys := slices.Collect(maps.Keys(set))
		// slices.Sort(keys)
		// fmt.Println(keys)
		for _, key := range keys {
			for _, button := range buttons {
				value := applyButton(button, key)
				set[value] = struct{}{}
			}
		}
	}

	keys := slices.Collect(maps.Keys(set))
	// slices.Sort(keys)
	// fmt.Println(keys)

	sum := 0

	for _, key := range keys {
		sum += key
	}

	return sum
}

func Problem05b(path string) int {
	lines := readLines(path)
	buttons := strings.Split(lines[0], " ")
	for i := 0; i < len(buttons); i++ {
		buttons[i] = buttons[i][1 : len(buttons[i])-1]
	}

	//fmt.Println(buttons)

	// Initialize a set of ints
	set := make(map[int]struct{})

	// Set to keep track of new keys
	newkeys := make(map[int]struct{})
	newkeys[0] = struct{}{}

	for {
		// gotta collect the slice if mutating
		keys := slices.Collect(maps.Keys(newkeys))
		// slices.Sort(keys)
		// fmt.Println(keys)
		newkeys = make(map[int]struct{})
		for _, key := range keys {
			for _, button := range buttons {
				value := applyButton(button, key)
				if value >= 0 && value < 10000 {
					if _, ok := set[value]; !ok {
						set[value] = struct{}{}
						newkeys[value] = struct{}{}
					}
				}
			}
		}
		if len(newkeys) == 0 {
			// fmt.Println("No new keys added")
			break
			// } else {
			// 	print := slices.Collect(maps.Keys(newkeys))
			// 	slices.Sort(print)
			// 	fmt.Println(print)
		}
	}

	keys := slices.Collect(maps.Keys(set))
	// slices.Sort(keys)
	// fmt.Println(keys)

	sum := 0

	for _, key := range keys {
		sum += key
	}

	return sum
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

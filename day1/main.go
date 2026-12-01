package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	count := flag.Int("count", 3, "Count of numbers to consider")
	useReal := flag.Bool("real", false, "Use real data")
	flag.Parse()

	filename := "test.input"
	if *useReal {
		filename = "real.input"
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal(err)
	}

	// how many times each number appears
	counts := map[int]int{}
	for _, field := range strings.Fields(string(data)) {
		n, err := strconv.Atoi(field)
		if err != nil {
			log.Fatalf("invalid number %q: %v", field, err)
		}
		counts[n]++
	}

	// most frequent first; ties broken by the smaller number
	keys := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})

	if *count < 1 || *count > len(keys) {
		log.Fatalf("count must be between 1 and %d", len(keys))
	}

	fmt.Println("Part One:", product(keys[:*count]))
	fmt.Println("Part Two:", product(keys[len(keys)-*count:]))
}

func product(nums []int) int {
	p := 1
	for _, n := range nums {
		p *= n
	}
	return p
}

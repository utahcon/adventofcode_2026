package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/utahcon/adventofcode_2026/internal/input"
)

const (
	PATHPATTERN = "roygbv"
	LONGORDER   = "rvbgyo"
)

func main() {
	data, err := input.Read()
	if err != nil {
		log.Fatal(err)
	}

	program := strings.TrimSpace(string(data))
	var longProgram string

	// rearrange to the longest path possible
	var sb strings.Builder
	for _, c := range LONGORDER {
		n := strings.Count(program, string(c))
		sb.WriteString(strings.Repeat(string(c), n))
		longProgram = sb.String()
	}

	fmt.Printf("Program (%d): %s\n", len(program), program)
	fmt.Printf("Long Program (%d): %s\n", len(longProgram), longProgram)

	fmt.Printf("Part One | Distance Traveled: %d\n", distance(program))
	fmt.Printf("Part Two | Distance Traveled: %d\n", distance(longProgram))
}

func distance(program string) int {
	path := PATHPATTERN
	pathIdx := 1
	for _, ch := range program {
		offset := strings.IndexRune(path[pathIdx:], ch)
		for offset == -1 {
			path += PATHPATTERN
			offset = strings.IndexRune(path[pathIdx:], ch)
		}
		pathIdx = pathIdx + offset + 1
	}
	return pathIdx - 1
}

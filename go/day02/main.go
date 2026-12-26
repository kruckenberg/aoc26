package main

import (
	"flag"
	"fmt"
	"log"

	"aoc/common"
)

func main() {
	inputPath := flag.String("input", common.DefaultInputPath(2), "path to puzzle input")
	flag.Parse()

	instructions, err := common.ReadInput(*inputPath);
	if err != nil {
		log.Fatal(err)
	}

	solution1, err := part1(instructions);
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(solution1)
}

func part1(instructions string) (int, error) {
	positions := map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6 }
	current := 'r'
	count := 0

	for _, waypoint := range instructions {
		now, ok:= positions[current]
		if !ok {
			return 0, fmt.Errorf("could not read instruction %v", current)	
		}
		next, ok := positions[waypoint]
		if !ok {
			return 0, fmt.Errorf("could not read instruction %v", current)	
		}

		if now < next {
			count +=  next - now
		} else if next < now {
			count += 6 - now
			count += next
		} else {
			count += 6
		}

		current = waypoint
	}

	return count, nil
}

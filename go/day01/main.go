package main

import (
	"cmp"
	"flag"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"aoc/common"
)

func main() {
	inputPath := flag.String("input", common.DefaultInputPath(1), "path to puzzle input")
	flag.Parse()

	input, err := common.ReadInput(*inputPath)
	if err != nil {
		log.Fatal(err)
	}

	part1, part2, err := solve(input)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(part1)
	fmt.Println(part2)
}

func solve(input string) (int, int, error) {
	freq := buildFrequencyMap(input)
	sorted := sortByFrequency(freq)

	if len(sorted) < 3 {
		return 0, 0, fmt.Errorf("need at least 3 unique IDs, got %d", len(sorted))
	}

	most, err := productOfIDs(sorted[:3])
	if err != nil {
		return 0, 0, err
	}
	least, err := productOfIDs(sorted[len(sorted)-3:])
	if err != nil {
		return 0, 0, err
	}

	return most, least, nil
}

func productOfIDs(ids []string) (int, error) {
	product := 1
	for _, id := range ids {
		n, err := strconv.Atoi(id)
		if err != nil {
			return 0, fmt.Errorf("parse ID %q: %w", id, err)
		}
		product *= n
	}

	return product, nil
}

func buildFrequencyMap(input string) map[string]int {
	ids := strings.Split(input, "\n")

	freq := make(map[string]int)

	for _, id := range ids {
		freq[id]++
	}

	return freq
}

func sortByFrequency(fm map[string]int) []string {
	toSort := make([]string, 0, len(fm))

	for id := range fm {
		toSort = append(toSort, id)
	}

	slices.SortFunc(toSort, func(a, b string) int {
		return cmp.Compare(fm[b], fm[a])
	})

	return toSort
}

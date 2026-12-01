package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	ids := mustParseInput(os.Stdin)
	counts := map[int]int{}
	for i := range ids {
		id := ids[i]
		counts[id]++
	}

	uniqueIDs := slices.Collect(maps.Keys(counts))
	slices.SortFunc(uniqueIDs, func(a, b int) int { return counts[b] - counts[a] })

	top3 := uniqueIDs[0:3]
	fmt.Printf("part 1: %d\n", top3[0]*top3[1]*top3[2])

	bottom3 := uniqueIDs[len(uniqueIDs)-3:]
	fmt.Printf("part 2: %d\n", bottom3[0]*bottom3[1]*bottom3[2])
}

func mustParseInput(r io.Reader) []int {
	scanner := bufio.NewScanner(r)
	ids := []int{}
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("failed to parse id %q: %v", line, err)
		}
		ids = append(ids, id)
	}
	if scanner.Err() != nil {
		log.Fatalf("encountered scanner error: %v", scanner.Err())
	}
	return ids
}

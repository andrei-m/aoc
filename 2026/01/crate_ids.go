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
	top3 := getTop3(ids)
	if len(top3) != 3 {
		log.Fatalf("expected exactly 3 elements, got %d", len(top3))
	}
	fmt.Printf("%d\n", top3[0]*top3[1]*top3[2])
}

func getTop3(ids []int) []int {
	counts := map[int]int{}
	for i := range ids {
		id := ids[i]
		counts[id]++
	}

	uniqueIDs := slices.Collect(maps.Keys(counts))
	slices.SortFunc(uniqueIDs, func(a, b int) int {
		return counts[b] - counts[a]
	})

	return uniqueIDs[0:3]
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

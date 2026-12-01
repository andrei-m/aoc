package main

import (
	"testing"

	"github.com/andrei-m/aoc/advent"
	"github.com/stretchr/testify/assert"
)

func Test_top3(t *testing.T) {
	ids := []int{9, 8, 9, 7, 3, 3, 7, 9}
	result := getTop3(ids)
	assert.True(t, advent.IntSliceContains(result, 9))
	assert.True(t, advent.IntSliceContains(result, 7))
	assert.True(t, advent.IntSliceContains(result, 3))
}

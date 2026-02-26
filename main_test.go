package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	var listA = []struct {
		in  int
		out int
	}{{0, 0},
		{1, 1},
		{-5, 0},
		{1000000, 1000000},
		{50, 50},
	}
	for _, l := range listA {
		assert.Equal(t, l.out, len(generateRandomElements(l.in)))
	}

}

func TestMaximum(t *testing.T) {
	var listB = []struct {
		in  []int
		out int
	}{{[]int{0}, 0},
		{[]int{1}, 1},
		{[]int{23, 45, 56}, 56},
		{[]int{37, 56, 78, 43}, 78},
		{[]int{5, 5, 5, 5}, 5},
		{[]int{-5, -6, 5}, 5},
	}
	for _, l := range listB {
		assert.Equal(t, l.out, maximum(l.in))
	}
}

func TestMaxChunks(t *testing.T) {
	var listB = []struct {
		in  []int
		out int
	}{{[]int{0}, 0},
		{[]int{1}, 1},
		{[]int{23, 45, 56}, 56},
		{[]int{37, 56, 78, 43, 56, 47, 87}, 87},
		{[]int{5, 5, 5, 5}, 5},
		{[]int{-5, -6, 5}, 5},
	}
	for _, l := range listB {
		assert.Equal(t, l.out, maxChunks(l.in))
	}
}

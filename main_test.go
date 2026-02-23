package main

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGenerateRandomElements(t *testing.T) {
	list := []int{0, 1, -5, 1000000, 50}
	data, err := generateRandomElements(list[0])
	assert.Error(t, err)
	assert.Nil(t, data)

	data, err = generateRandomElements(list[1])
	assert.NoError(t, err)
	assert.Equal(t, list[1], len(data))

	data, err = generateRandomElements(list[2])
	assert.Error(t, err)
	assert.Nil(t, data)

	data, err = generateRandomElements(list[3])
	assert.NoError(t, err)
	assert.Equal(t, list[3], len(data))

	data, err = generateRandomElements(list[4])
	assert.NoError(t, err)
	assert.Equal(t, list[4], len(data))
}

func TestMaximum(t *testing.T) {
	list := [][]int{
		{},
		{0},
		{1},
		{23, 45, 56},
		{37, 56, 78, 43},
		{5, 5, 5, 5},
		{-5, -6, 5},
	}

	max, err := maximum(list[0])
	assert.Error(t, err)
	assert.Equal(t, 0, max)

	for i := 1; i <= 5; i++ {
		max, err = maximum(list[i])
		assert.NoError(t, err)
		assert.Equal(t, slices.Max(list[i]), max)
	}

	max, err = maximum(list[6])
	assert.Error(t, err)
	assert.Equal(t, 0, max)
}

func TestMaxChunks(t *testing.T) {
	list := [][]int{
		{},
		{0},
		{1},
		{23, 45, 56},
		{37, 56, 78, 43, 56, 56, 76},
		{5, 5, 5, 5},
		{-5, -6, 5},
	}

	max, err := maximum(list[0])
	assert.Error(t, err)
	assert.Equal(t, 0, max)

	for i := 1; i <= 5; i++ {
		max, err = maximum(list[i])
		assert.NoError(t, err)
		assert.Equal(t, slices.Max(list[i]), max)
	}

	max, err = maximum(list[6])
	assert.Error(t, err)
	assert.Equal(t, 0, max)
}

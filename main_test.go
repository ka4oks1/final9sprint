package main

import (
	"github.com/stretchr/testify/assert"

	"testing"
)

// Пишите тесты в этом файле
type TestRandom struct {
	Expected int
	Actual   int
}
type TestMax struct {
	Expected int
	Actual   []int
}

func TestGenerateRandomElements(t *testing.T) {

	table := map[string]TestRandom{
		"zero elements":       {0, 0},
		"negative size":       {0, -5},
		"size count elements": {SIZE, SIZE},
		"255 element":         {255, 255},
	}

	for _, v := range table {

		newSlice := generateRandomElements(v.Actual)
		assert.Equal(t, v.Expected, len(newSlice))
	}

}

// maximum returns the maximum number of elements.
func TestMaximum(t *testing.T) {

	table := map[string]TestMax{
		"zero elements": {0, []int{}},
		"one element":   {1, []int{1}},
		"more element":  {6, []int{4, 2, 5, 6}},
	}

	for _, v := range table {

		MaxChunks := maximum(v.Actual)
		assert.Equal(t, v.Expected, MaxChunks)
	}
}

// maxChunks returns the maximum number of elements in a chunks.
func TestMaxChunks(t *testing.T) {
	// ваш код здесь
	table := map[string]TestMax{
		"zero elements": {0, []int{}},
		"one element":   {1, []int{1}},
		"more element":  {6, []int{4, 2, 5, 6}},
		"big element":   {52222222222222, []int{444444444, 25555555555, 52222222222222, 6}},
	}

	for _, v := range table {

		MaxChunks := maximum(v.Actual)
		assert.Equal(t, v.Expected, MaxChunks)
	}

}

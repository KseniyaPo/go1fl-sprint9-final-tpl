package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	assert.Len(t, generateRandomElements(-1), 0)
	assert.Len(t, generateRandomElements(0), 0)
	assert.Len(t, generateRandomElements(100), 100)
}

func TestMaximum(t *testing.T) {
	assert.Equal(t, 0, maximum([]int{}))
	assert.Equal(t, 1, maximum([]int{1}))
	assert.Equal(t, -1, maximum([]int{-1}))
	assert.Equal(t, -2, maximum([]int{-3, -2}))
	assert.Equal(t, 1, maximum([]int{1, 0, 0}))
	assert.Equal(t, 2, maximum([]int{0, 2, 0}))
	assert.Equal(t, 3, maximum([]int{0, 0, 3}))
}

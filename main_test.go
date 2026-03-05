package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Пишите тесты в этом файле
func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "generate empty array for negative size",
			size: -1,
			want: 0,
		},
		{
			name: "generate empty array",
			size: 0,
			want: 0,
		},
		{
			name: "generate array with 100_000 elements",
			size: 100_000,
			want: 100_000,
		},
		{
			name: "generate array with 100_000_000 elements",
			size: 100_000_000,
			want: 100_000_000,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			elements := generateRandomElements(test.size)
			assert.Len(t, elements, test.want)
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name     string
		elements []int
		want     int
	}{
		{
			name:     "find maximum in empty array",
			elements: []int{},
			want:     0,
		},
		{
			name:     "find maximum in array with one element",
			elements: []int{1},
			want:     1,
		},
		{
			name:     "find maximum in array with one negative element",
			elements: []int{-1},
			want:     -1,
		},
		{
			name:     "find maximum in array with many elements",
			elements: []int{0, 9, 2, 7, 4, 5, 6, 3, 8, 1},
			want:     9,
		},
		{
			name:     "find maximum in array with many negative elements",
			elements: []int{-4, -5, -6, -2, -7, -8, -9},
			want:     -2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			max := maximum(test.elements)
			assert.Equal(t, test.want, max)
		})
	}
}

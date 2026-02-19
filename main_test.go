package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("positive size", func(t *testing.T) {
		size := 10
		slice := generateRandomElements(size)
		if len(slice) != size {
			t.Errorf("expected length %d,got %d", size, len(slice))
		}
		for i, v := range slice {
			if v <= 0 {
				t.Errorf("element at index %d is not positive: %d", i, v)
			}
		}
	})

	t.Run("zero size", func(t *testing.T) {
		slice := generateRandomElements(0)
		if len(slice) != 0 {
			t.Errorf("expected empty slice,got length %d", len(slice))
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("empty slice", func(t *testing.T) {
		if got := maximum([]int{}); got != 0 {
			t.Errorf("expected 0,got %d", got)
		}
	})

	t.Run("single element", func(t *testing.T) {
		if got := maximum([]int{42}); got != 42 {
			t.Errorf("expected 42, got %d", got)
		}
	})

	testCases := []struct {
		name string
		data []int
		want int
	}{
		{"max at beginning", []int{100, 1, 2, 3}, 100},
		{"max in middle", []int{1, 100, 2, 3}, 100},
		{"max at end", []int{1, 2, 3, 100}, 100},
		{"all same", []int{5, 5, 5, 5}, 5},
		{"negative numbers", []int{-10, -5, -20}, -5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := maximum(tc.data); got != tc.want {
				t.Errorf("expected %d, got %d", tc.want, got)
			}
		})
	}
}

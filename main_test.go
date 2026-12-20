package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("size zero", func(t *testing.T) {
		if got := generateRandomElements(0); got != nil {
			t.Errorf("got = %v, want nil", got)
		}
	})

	t.Run("negative size", func(t *testing.T) {
		if got := generateRandomElements(-5); got != nil {
			t.Errorf("got = %v, want nil", got)
		}
	})

	t.Run("positive size", func(t *testing.T) {
		got := generateRandomElements(100)
		if len(got) != 100 {
			t.Errorf("len = %d, want 100", len(got))
		}
		for i, v := range got {
			if v <= 0 {
				t.Errorf("got[%d] = %d, want positive", i, v)
			}
		}
	})
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{

		{"nil", nil, 0},
		{"empty", []int{}, 0},
		{"single", []int{42}, 42},
		{"multiple", []int{1, 5, 3, 2}, 5},
		{"ascending", []int{1, 2, 3, 4, 5}, 5},
		{"descending", []int{5, 4, 3, 2, 1}, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum(%v) = %d, want %d", tt.data, got, tt.want)
			}
		})
	}
}

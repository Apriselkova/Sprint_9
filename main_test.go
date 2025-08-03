package main

import (
	"testing"
)

func TestGenerateRandomElements(t *testing.T) {
	tests := []struct {
		name string
		size int
		want int
	}{
		{
			name: "Нулевой размер",
			size: 0,
			want: 0,
		},
		{
			name: "Размер 1",
			size: 1,
			want: 1,
		},
		{
			name: "Средний размер",
			size: 1000,
			want: 1000,
		},
		{
			name: "Большой размер",
			size: 1_000_000,
			want: 1_000_000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := generateRandomElements(tt.size)
			if len(got) != tt.want {
				t.Errorf("generateRandomElements() = длина %d, ожидалось %d", len(got), tt.want)
			}
		})
	}
}

func TestMaximum(t *testing.T) {
	tests := []struct {
		name string
		data []int
		want int
	}{
		{
			name: "Пустой слайс",
			data: []int{},
			want: 0,
		},
		{
			name: "Слайс с одним элементом",
			data: []int{42},
			want: 42,
		},
		{
			name: "Все элементы одинаковые",
			data: []int{5, 5, 5, 5},
			want: 5,
		},
		{
			name: "Отрицательные числа",
			data: []int{-10, -5, -20, -1},
			want: -1,
		},
		{
			name: "Положительные числа",
			data: []int{10, 20, 5, 15},
			want: 20,
		},
		{
			name: "Смешанные числа",
			data: []int{-5, 0, 5, -10, 10},
			want: 10,
		},
		{
			name: "Максимум в начале",
			data: []int{100, 1, 2, 3},
			want: 100,
		},
		{
			name: "Максимум в конце",
			data: []int{1, 2, 3, 100},
			want: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maximum(tt.data); got != tt.want {
				t.Errorf("maximum() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

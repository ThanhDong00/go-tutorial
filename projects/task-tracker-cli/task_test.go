package main

import "testing"

func TestNextID(t *testing.T) {
	tasks := []Task{{ID: 1}, {ID: 3}}

	got := nextID(tasks)
	want := 4

	if got != want {
		t.Errorf("nextID() = %d, want %d", got, want)
	}
}

func TestFindIndex(t *testing.T) {
	tasks := []Task{{ID: 1}, {ID: 3}}

	got := findIndex(tasks, 1)
	want := 0

	if got != want {
		t.Errorf("findIndex() = %d, want %d", got, want)
	}
}

func TestFindIndex2(t *testing.T) {
	tasks := []Task{{ID: 1}, {ID: 3}}

	got := findIndex(tasks, 2)
	want := -1

	if got != want {
		t.Errorf("findIndex() = %d, want %d", got, want)
	}
}

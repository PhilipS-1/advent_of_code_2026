package main

import (
	"os"
	"testing"
)

func TestPart1(t *testing.T) {
	data, err := os.ReadFile("test_input.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := part1(string(data))
	want := 186276
	if got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	data, err := os.ReadFile("test_input.txt")
	if err != nil {
		t.Fatal(err)
	}
	got := part2(string(data))
	want := 193050
	if got != want {
		t.Errorf("part1 = %d, want %d", got, want)
	}
}

package main

import "testing"

func TestOrUnknown(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "known value", in: "credit", want: "credit"},
		{name: "empty value", in: "", want: "(unknown)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := orUnknown(tt.in); got != tt.want {
				t.Errorf("orUnknown(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestSafeDiv(t *testing.T) {
	tests := []struct {
		name string
		a    float64
		b    int
		want float64
	}{
		{name: "normal division", a: 10, b: 4, want: 2.5},
		{name: "zero denominator", a: 10, b: 0, want: 0},
		{name: "zero numerator", a: 0, b: 4, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := safeDiv(tt.a, tt.b); got != tt.want {
				t.Errorf("safeDiv(%v, %d) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

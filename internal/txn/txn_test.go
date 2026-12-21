package txn

import "testing"

func TestCardKey(t *testing.T) {
	tests := []struct {
		name string
		txn  Transaction
		want string
	}{
		{"all parts present", Transaction{Card1: "13926", Card2: "404", Addr1: "315"}, "13926_404_315"},
		{"missing card2", Transaction{Card1: "13926", Addr1: "315"}, "13926__315"},
		{"all empty", Transaction{}, "__"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.txn.CardKey(); got != tc.want {
				t.Errorf("CardKey() = %q, want %q", got, tc.want)
			}
		})
	}
}
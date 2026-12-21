package txn

import (
	"errors"
	"io"
	"strings"
	"testing"
)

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

func TestReader_ParsesRowsInAnyColumnOrder(t *testing.T) {
	csvData := `V1,TransactionAmt,isFraud,TransactionID,TransactionDT,ProductCD,card1,card2,card4,card6,addr1,P_emaildomain,C1
1.0,68.5,0,2987000,86400,W,13926,,discover,credit,315,,1
,29.0,1,2987001,86401,C,2755,404,mastercard,debit,,gmail.com,2
`
	r, err := NewReader(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}

	got, err := r.Next()
	if err != nil {
		t.Fatalf("first row: %v", err)
	}
	if got.ID != 2987000 || got.Amount != 68.5 || got.IsFraud || got.Card4 != "discover" {
		t.Errorf("first row parsed wrong: %+v", got)
	}

	got, err = r.Next()
	if err != nil {
		t.Fatalf("second row: %v", err)
	}
	if !got.IsFraud || got.EmailDomain != "gmail.com" {
		t.Errorf("second row parsed wrong: %+v", got)
	}

	if _, err = r.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("expected io.EOF at end, got %v", err)
	}
}

func TestNewReader_MissingColumn(t *testing.T) {
	_, err := NewReader(strings.NewReader("TransactionID,isFraud\n1,0\n"))
	if err == nil || !strings.Contains(err.Error(), "missing required column") {
		t.Fatalf("expected missing-column error, got %v", err)
	}
}

func TestReader_BadAmountReportsLine(t *testing.T) {
	csvData := `TransactionID,isFraud,TransactionDT,TransactionAmt,ProductCD,card1,card2,card4,card6,addr1,P_emaildomain
1,0,10,not-a-number,W,1,2,visa,debit,3,
`
	r, err := NewReader(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}
	_, err = r.Next()
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("expected error mentioning line 2, got %v", err)
	}
}

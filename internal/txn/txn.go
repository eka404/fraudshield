package txn

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
)

type Transaction struct {
	ID          int64   `json:"transaction_id"`
	DT          int64   `json:"transaction_dt"`
	Amount      float64 `json:"amount"`
	ProductCD   string  `json:"product_cd"`
	Card1       string  `json:"card1"`
	Card2       string  `json:"card2"`
	Card4       string  `json:"card_network"`
	Card6       string  `json:"card_type"`
	Addr1       string  `json:"addr1"`
	EmailDomain string  `json:"email_domain"`
	IsFraud     bool    `json:"is_fraud"`
}

func (t Transaction) CardKey() string {
	return t.Card1 + "_" + t.Card2 + "_" + t.Addr1
}

var requiredColumns = []string{
	"TransactionID", "isFraud", "TransactionDT", "TransactionAmt", "ProductCD",
	"card1", "card2", "card4", "card6", "addr1", "P_emaildomain",
}

type Reader struct {
	csv *csv.Reader
	col map[string]int
}

func NewReader(r io.Reader) (*Reader, error) {
	cr := csv.NewReader(r)
	cr.ReuseRecord = true

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("reading header: %w", err)
	}

	col := make(map[string]int, len(header))
	for i, name := range header {
		col[name] = i
	}
	for _, name := range requiredColumns {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("missing required column %q", name)
		}
	}
	return &Reader{csv: cr, col: col}, nil
}

func (r *Reader) Next() (Transaction, error) {
	rec, err := r.csv.Read()
	if errors.Is(err, io.EOF) {
		return Transaction{}, io.EOF
	}
	if err != nil {
		return Transaction{}, fmt.Errorf("reading row: %w", err)
	}

	line, _ := r.csv.FieldPos(0)
	get := func(name string) string { return rec[r.col[name]] }

	var t Transaction
	if t.ID, err = strconv.ParseInt(get("TransactionID"), 10, 64); err != nil {
		return Transaction{}, fmt.Errorf("line %d: bad TransactionID: %w", line, err)
	}
	if t.DT, err = strconv.ParseInt(get("TransactionDT"), 10, 64); err != nil {
		return Transaction{}, fmt.Errorf("line %d: bad TransactionDT: %w", line, err)
	}
	if t.Amount, err = strconv.ParseFloat(get("TransactionAmt"), 64); err != nil {
		return Transaction{}, fmt.Errorf("line %d: bad TransactionAmt: %w", line, err)
	}
	t.IsFraud = get("isFraud") == "1"

	t.ProductCD = get("ProductCD")
	t.Card1 = get("card1")
	t.Card2 = get("card2")
	t.Card4 = get("card4")
	t.Card6 = get("card6")
	t.Addr1 = get("addr1")
	t.EmailDomain = get("P_emaildomain")

	return t, nil
}

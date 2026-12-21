package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"text/tabwriter"
	"time"

	"github.com/eka404/fraudshield/internal/txn"
)

type group struct {
	total, fraud int
}

func (g group) rate() float64 {
	if g.total == 0 {
		return 0
	}
	return 100 * float64(g.fraud) / float64(g.total)
}

func main() {
	path := flag.String("file", "data/train_transaction.csv", "path to the transactions CSV")
	flag.Parse()

	start := time.Now()

	f, err := os.Open(*path)
	if err != nil {
		log.Fatalf("open: %v", err)
	}
	defer f.Close()

	r, err := txn.NewReader(bufio.NewReaderSize(f, 1<<20))
	if err != nil {
		log.Fatalf("header: %v", err)
	}

	var (
		all        group
		byProduct  = map[string]*group{}
		byNetwork  = map[string]*group{}
		byCardType = map[string]*group{}
		byHour     = map[string]*group{}
		perCard    = map[string]int{}
		sumLegit   float64
		sumFraud   float64
		minDT      int64 = -1
		maxDT      int64
	)

	for {
		t, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.Fatalf("row: %v", err)
		}

		all.total++
		if t.IsFraud {
			all.fraud++
			sumFraud += t.Amount
		} else {
			sumLegit += t.Amount
		}

		add(byProduct, orUnknown(t.ProductCD), t.IsFraud)
		add(byNetwork, orUnknown(t.Card4), t.IsFraud)
		add(byCardType, orUnknown(t.Card6), t.IsFraud)
		hour := (t.DT % 86400) / 3600
		add(byHour, fmt.Sprintf("%02d", hour), t.IsFraud)
		perCard[t.CardKey()]++

		if minDT == -1 || t.DT < minDT {
			minDT = t.DT
		}
		if t.DT > maxDT {
			maxDT = t.DT
		}
	}

	if all.total == 0 {
		log.Fatal("no rows found")
	}

	repeatCards, txnsOnRepeatCards := 0, 0
	for _, n := range perCard {
		if n > 1 {
			repeatCards++
			txnsOnRepeatCards += n
		}
	}

	legit := all.total - all.fraud
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)

	fmt.Fprintf(w, "== Overview ==\n")
	fmt.Fprintf(w, "transactions\t%d\n", all.total)
	fmt.Fprintf(w, "fraud\t%d (%.2f%%)\n", all.fraud, all.rate())
	fmt.Fprintf(w, "time span\t%.1f days\n", float64(maxDT-minDT)/86400)
	fmt.Fprintf(w, "avg amount (legit)\t%.2f\n", safeDiv(sumLegit, legit))
	fmt.Fprintf(w, "avg amount (fraud)\t%.2f\n", safeDiv(sumFraud, all.fraud))
	fmt.Fprintf(w, "unique card keys\t%d\n", len(perCard))
	fmt.Fprintf(w, "card keys with 2+ txns\t%d (cover %.1f%% of all txns)\n",
		repeatCards, 100*float64(txnsOnRepeatCards)/float64(all.total))

	printGroups(w, "By product (ProductCD)", byProduct)
	printGroups(w, "By card network (card4)", byNetwork)
	printGroups(w, "By card type (card6)", byCardType)
	printGroups(w, "Fraud rate by hour", byHour)

	w.Flush()
	fmt.Printf("\ndone in %s\n", time.Since(start).Round(time.Millisecond))
}

func add(m map[string]*group, key string, isFraud bool) {
	g, ok := m[key]
	if !ok {
		g = &group{}
		m[key] = g
	}
	g.total++
	if isFraud {
		g.fraud++
	}
}

func printGroups(w io.Writer, title string, m map[string]*group) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return m[keys[i]].total > m[keys[j]].total })

	fmt.Fprintf(w, "\n== %s ==\n", title)
	fmt.Fprintf(w, "value\ttxns\tfraud\tfraud rate\n")
	for _, k := range keys {
		g := m[k]
		fmt.Fprintf(w, "%s\t%d\t%d\t%.2f%%\n", k, g.total, g.fraud, g.rate())
	}
}

func orUnknown(s string) string {
	if s == "" {
		return "(unknown)"
	}
	return s
}

func safeDiv(a float64, b int) float64 {
	if b == 0 {
		return 0
	}
	return a / float64(b)
}

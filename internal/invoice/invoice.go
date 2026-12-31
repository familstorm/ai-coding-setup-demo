// Package invoice reads invoices from CSV and finds the ones that are overdue.
package invoice

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"time"
)

// DateLayout is the only date format that the CSV file and the command accept.
const DateLayout = "2006-01-02"

var header = []string{"number", "customer", "due_date", "amount_cents", "paid"}

// Invoice is one row of the CSV file. Money is in cents, never in floating point.
type Invoice struct {
	Number      string
	Customer    string
	Due         time.Time
	AmountCents int64
	Paid        bool
}

// Overdue is an unpaid invoice with the number of days since its due date.
type Overdue struct {
	Invoice
	Days int
}

// Read parses the CSV file. It stops at the first bad row and names its line.
func Read(r io.Reader) ([]Invoice, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(header)
	first, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("the file is empty")
	}
	if err != nil {
		return nil, err
	}
	if !slices.Equal(first, header) {
		return nil, fmt.Errorf("line 1: header is %q, want %q", first, header)
	}
	var out []Invoice
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		inv, err := parse(rec)
		if err != nil {
			line, _ := cr.FieldPos(0)
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		out = append(out, inv)
	}
}

func parse(rec []string) (Invoice, error) {
	if rec[0] == "" {
		return Invoice{}, errors.New("number is empty")
	}
	due, err := time.Parse(DateLayout, rec[2])
	if err != nil {
		return Invoice{}, fmt.Errorf("due_date %q is not YYYY-MM-DD", rec[2])
	}
	cents, err := strconv.ParseInt(rec[3], 10, 64)
	if err != nil || cents < 0 {
		return Invoice{}, fmt.Errorf("amount_cents %q is not a whole number of 0 or more", rec[3])
	}
	paid, err := strconv.ParseBool(rec[4])
	if err != nil {
		return Invoice{}, fmt.Errorf("paid %q is not true or false", rec[4])
	}
	return Invoice{Number: rec[0], Customer: rec[1], Due: due, AmountCents: cents, Paid: paid}, nil
}

// FindOverdue returns the unpaid invoices that were due before today, oldest first.
// An invoice that is due today is not overdue.
func FindOverdue(invoices []Invoice, today time.Time) []Overdue {
	var out []Overdue
	for _, inv := range invoices {
		if inv.Paid || !inv.Due.Before(today) {
			continue
		}
		out = append(out, Overdue{Invoice: inv, Days: int(today.Sub(inv.Due).Hours() / 24)})
	}
	slices.SortStableFunc(out, func(a, b Overdue) int { return a.Due.Compare(b.Due) })
	return out
}

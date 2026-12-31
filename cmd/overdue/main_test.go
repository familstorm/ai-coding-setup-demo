package main

import (
	"strings"
	"testing"
	"time"
)

const sample = "../../testdata/invoices.csv"

func TestRunMinDays(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"-file", sample, "-today", "2026-12-31", "-min-days", "11"}, &out, time.Now()); err != nil {
		t.Fatal(err)
	}
	want := `NUMBER   CUSTOMER        DAYS  AMOUNT
INV-001  Example Bakery  46    1250.00
INV-003  Example Bakery  11    300.00
TOTAL    2 overdue             1550.00
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestRunRejectsNonpositiveMinDays(t *testing.T) {
	for _, value := range []string{"0", "-1"} {
		err := run([]string{"-file", sample, "-min-days", value}, &strings.Builder{}, time.Now())
		if err == nil || !strings.Contains(err.Error(), "-min-days") {
			t.Errorf("-min-days %s: got %v, want error naming -min-days", value, err)
		}
	}
}

func TestRunPrintsOverdueInvoices(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"-file", sample, "-today", "2026-12-31"}, &out, time.Now()); err != nil {
		t.Fatal(err)
	}
	want := `NUMBER   CUSTOMER        DAYS  AMOUNT
INV-001  Example Bakery  46    1250.00
INV-003  Example Bakery  11    300.00
INV-005  Test Florist    3     75.25
TOTAL    3 overdue             1625.25
`
	if out.String() != want {
		t.Fatalf("got:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestRunRejectsBadArguments(t *testing.T) {
	for _, args := range [][]string{
		{"-file", sample, "-today", "31/12/2026"},
		{"-file", "no-such-file.csv"},
	} {
		if err := run(args, &strings.Builder{}, time.Now()); err == nil {
			t.Errorf("run(%q) gave no error", args)
		}
	}
}

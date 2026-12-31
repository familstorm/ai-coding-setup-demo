// Command overdue prints the unpaid invoices that are past their due date.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"time"

	"github.com/familstorm/ai-coding-setup-demo/internal/invoice"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, "overdue:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer, now time.Time) error {
	fs := flag.NewFlagSet("overdue", flag.ContinueOnError)
	file := fs.String("file", "testdata/invoices.csv", "CSV file to read")
	date := fs.String("today", now.Format(invoice.DateLayout), "date to compare with, YYYY-MM-DD")
	if err := fs.Parse(args); err != nil {
		return err
	}
	today, err := time.Parse(invoice.DateLayout, *date)
	if err != nil {
		return fmt.Errorf("-today %q is not YYYY-MM-DD", *date)
	}
	f, err := os.Open(*file)
	if err != nil {
		return err
	}
	defer f.Close()
	invoices, err := invoice.Read(f)
	if err != nil {
		return fmt.Errorf("%s: %w", *file, err)
	}

	list := invoice.FindOverdue(invoices, today)
	var total int64
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "NUMBER\tCUSTOMER\tDAYS\tAMOUNT")
	for _, o := range list {
		total += o.AmountCents
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n", o.Number, o.Customer, o.Days, money(o.AmountCents))
	}
	fmt.Fprintf(w, "TOTAL\t%d overdue\t\t%s\n", len(list), money(total))
	return w.Flush()
}

func money(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

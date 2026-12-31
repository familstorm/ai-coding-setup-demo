package invoice

import (
	"strings"
	"testing"
	"time"
)

func day(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse(DateLayout, s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

const head = "number,customer,due_date,amount_cents,paid\n"

func TestReadRejectsBadInput(t *testing.T) {
	tests := map[string]struct{ in, want string }{
		"empty file":      {"", "empty"},
		"wrong header":    {"a,b,c,d,e\n", "line 1"},
		"missing field":   {head + "INV-1,A,2026-01-01,100\n", "line 2"},
		"no number":       {head + ",A,2026-01-01,100,false\n", "number is empty"},
		"bad date":        {head + "INV-1,A,01/02/2026,100,false\n", "due_date"},
		"decimal amount":  {head + "INV-1,A,2026-01-01,10.50,false\n", "amount_cents"},
		"negative amount": {head + "INV-1,A,2026-01-01,-1,false\n", "amount_cents"},
		"bad paid, row 3": {head + "INV-1,A,2026-01-01,1,true\nINV-2,A,2026-01-01,1,maybe\n", "line 3"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := Read(strings.NewReader(tc.in))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want text %q", err, tc.want)
			}
		})
	}
}

func TestFindOverdue(t *testing.T) {
	today := day(t, "2026-12-31")
	in := []Invoice{
		{Number: "yesterday", Due: day(t, "2026-12-30")},
		{Number: "today", Due: today},
		{Number: "tomorrow", Due: day(t, "2027-01-01")},
		{Number: "paid", Due: day(t, "2026-01-01"), Paid: true},
		{Number: "oldest", Due: day(t, "2026-12-01")},
	}
	got := FindOverdue(in, today)
	if len(got) != 2 || got[0].Number != "oldest" || got[0].Days != 30 || got[1].Number != "yesterday" || got[1].Days != 1 {
		t.Fatalf("got %+v", got)
	}
}

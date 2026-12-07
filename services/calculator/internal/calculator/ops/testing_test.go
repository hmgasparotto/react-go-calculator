package ops

import (
	"errors"
	"testing"
)

// opCase is one row of an operation's table test.
type opCase struct {
	name    string
	args    []string
	want    string
	wantErr error
}

// runOpCases applies the operation with the given id to every case using
// the default registry and compares the formatted result.
func runOpCases(t *testing.T, id string, cases []opCase) {
	t.Helper()
	reg, err := Default(Settings{Precision: DefaultPrecision})
	if err != nil {
		t.Fatalf("Default() error = %v", err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := make([]*Value, len(tc.args))
			for i, a := range tc.args {
				v, err := reg.ParseNumber(a)
				if err != nil {
					t.Fatalf("ParseNumber(%q) error = %v", a, err)
				}
				args[i] = v
			}
			got, err := reg.Apply(id, args...)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("Apply(%s, %v) error = %v, want %v", id, tc.args, err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Apply(%s, %v) error = %v", id, tc.args, err)
			}
			if s := Format(got); s != tc.want {
				t.Errorf("Apply(%s, %v) = %s, want %s", id, tc.args, s, tc.want)
			}
		})
	}
}

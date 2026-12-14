package domain

import (
	"errors"
	"testing"
)

func TestEducationGroup(t *testing.T) {
	for _, test := range []struct {
		input, want string
		invalid     bool
	}{
		{"  бивт — 25_015  ", "БИВТ-25-015", false},
		{"ёю\t24--1", "ЁЮ-24-1", false},
		{"абвгде–23–99", "АБВГДЕ-23-99", false},
		{"\u00a0 ", "", false},
		{"IVT-25-15", "", true},
		{"Б-25-1", "", true},
		{"АБВГДЕЁ-25-1", "", true},
		{"БИВТ-2025-1", "", true},
		{"БИВТ-25-1000", "", true},
		{"-БИВТ-25-1", "", true},
		{"БИВТ-25-1-", "", true},
		{"бивт 25 4 8", "БИВТ-25-4-8", false},
		{"БПМ-26-6-4", "БПМ-26-6-4", false},
		{"БПМ-23-РК-1", "БПМ-23-РК-1", false},
		{" бпм 23_рк–1 ", "БПМ-23-РК-1", false},
		{"БПМ-23-РК", "", true},
		{"БПМ-23-РК-1000", "", true},
		{"БИВТ-25-4-8-1", "", true},
		{"БИВТ-25-4-1000", "", true},
		{"БИВТ-25-1\x00", "", true},
	} {
		t.Run(test.input, func(t *testing.T) {
			got, err := (EducationUpdate{FromMisis: true, Group: &test.input}).Normalize()
			if test.invalid {
				if !errors.Is(err, ErrInvalidGroup) {
					t.Fatalf("error = %v, want invalid group", err)
				}
				return
			}
			if err != nil || got.Group == nil || *got.Group != test.want {
				t.Fatalf("group = %+v, error = %v, want %q", got, err, test.want)
			}
		})
	}
}

func TestEducationAffiliation(t *testing.T) {
	institute, group := "ikn", "invalid"
	outside, err := (EducationUpdate{University: "  МФТИ ", InstituteID: &institute, Group: &group}).Normalize()
	if err != nil || outside.University != "МФТИ" || *outside.InstituteID != "" || *outside.Group != "" {
		t.Fatalf("external education: %+v, %v", outside, err)
	}
	internal, err := (EducationUpdate{FromMisis: true, University: "МФТИ"}).Normalize()
	if err != nil || internal.University != "" || internal.InstituteID != nil || internal.Group != nil {
		t.Fatalf("internal education: %+v, %v", internal, err)
	}
}

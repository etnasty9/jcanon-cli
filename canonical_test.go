package main

import (
	"encoding/json"
	"testing"
)

func TestCanonicalize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "sorts keys",
			in:   `{"b":2,"a":1}`,
			want: `{"a":1,"b":2}`,
		},
		{
			name: "nested values",
			in:   `{"z":{"b":true,"a":null},"a":[3,2,1]}`,
			want: `{"a":[3,2,1],"z":{"a":null,"b":true}}`,
		},
		{
			name: "trims decimal zeros",
			in:   `{"n":1.2300}`,
			want: `{"n":1.23}`,
		},
		{
			name: "expands positive exponent",
			in:   `{"n":1e3}`,
			want: `{"n":1000}`,
		},
		{
			name: "collapses negative zero",
			in:   `{"n":-0}`,
			want: `{"n":0}`,
		},
		{
			name: "expands negative exponent",
			in:   `{"n":1e-3}`,
			want: `{"n":0.001}`,
		},
		{
			name: "last duplicate wins",
			in:   `{"a":1,"a":2}`,
			want: `{"a":2}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Canonicalize([]byte(tt.in))
			if err != nil {
				t.Fatalf("Canonicalize() error = %v", err)
			}
			if string(got) != tt.want {
				t.Fatalf("Canonicalize() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestCanonicalizeRejectsTrailingValue(t *testing.T) {
	if _, err := Canonicalize([]byte(`{"a":1}{"b":2}`)); err == nil {
		t.Fatal("expected trailing value error")
	}
}

func TestNormalizeNumber(t *testing.T) {
	tests := []struct {
		name string
		in   json.Number
		want string
	}{
		{name: "integer", in: json.Number("42"), want: "42"},
		{name: "decimal", in: json.Number("1.2300"), want: "1.23"},
		{name: "exponent", in: json.Number("1e3"), want: "1000"},
		{name: "small", in: json.Number("1e-7"), want: "0.0000001"},
		{name: "negative", in: json.Number("-12.3400e2"), want: "-1234"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeNumber(tt.in)
			if err != nil {
				t.Fatalf("NormalizeNumber() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("NormalizeNumber() = %s, want %s", got, tt.want)
			}
		})
	}
}

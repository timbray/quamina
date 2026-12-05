//go:build go1.24

package csv_test

import (
	"testing"

	"quamina.net/go/quamina/v2/csv"
)

func BenchmarkFlatten(b *testing.B) {
	tests := []struct {
		Name string
		Data string
	}{
		{"Base", "aaa,bbb,ccc"},
		{"UTF-8", "a😁a,b😁😁,😁😁😁"},
		{"Quoted", `"aaa","bbb","ccc"`},
		{"Quoted with \\n", "\"aaa\",\"b\nbb\",\"ccc\""},
		{"Escape quote", `"aaa","b""bb","ccc"`},
		{"Escape quote last field", `"aaa","bbb","c""cc"`},
	}

	for _, tt := range tests {
		b.Run(tt.Name, func(b *testing.B) {
			b.ReportAllocs()
			record := []byte(tt.Data)
			fc := csv.NewFlattenRecord(',', []byte("A,B,C"))
			for b.Loop() {
				fc.Flatten(record, nil)
			}
		})
	}
}

func BenchmarkFlattenSlow(b *testing.B) {
	tests := []struct {
		Name string
		Data string
	}{
		{"Base", "aaa,bbb,ccc"},
		{"UTF-8", "a😁a,b😁😁,😁😁😁"},
		{"Quoted", `"aaa","bbb","ccc"`},
		{"Quoted with \\n", "\"aaa\",\"b\nbb\",\"ccc\""},
		{"Escape quote", `"aaa","b""bb","ccc"`},
		{"Escape quote last field", `"aaa","bbb","c""cc"`},
	}

	for _, tt := range tests {
		b.Run(tt.Name, func(b *testing.B) {
			b.ReportAllocs()
			record := []byte(tt.Data)
			fc := NewFlattenSlowCSVRecord(',', "A,B,C")
			for b.Loop() {
				fc.Flatten(record, nil)
			}
		})
	}
}

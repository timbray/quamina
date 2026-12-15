//go:build go1.24

package csv

import (
	"testing"
)

func BenchmarkSplitHeader(b *testing.B) {
	// Expect to have 1 allocation + at most 1 per escape.
	headers := [][]byte{
		[]byte("a,b,c"),
		[]byte(`"a","b","c"`),
		[]byte(`"a""""aa",b,c`),
	}
	for _, header := range headers {
		b.Run(string(header), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				_, err := splitHeader(',', header)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkFlatten(b *testing.B) {
	// Expect to have 1 allocation per unquoted field
	// + at most 1 per escape.
	tests := []struct {
		Data string
	}{
		{"aaa,bbb,ccc"},
		{"a😁a,b😁😁,😁😁😁"},
		{`"aaa","bbb","ccc"`},
		{"\"aaa\",\"b\nbb\",\"ccc\""},
		{`"aaa","b""bb","ccc"`},
		{`"aaa","bbb","c""cc"`},
	}

	tracker := newFakeSegmentsTracker("A", "B", "C")
	for _, tt := range tests {
		b.Run(tt.Data, func(b *testing.B) {
			b.ReportAllocs()
			record := []byte(tt.Data)
			fc, err := NewFlattenCSVRecord(',', []byte("A,B,C"))
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				_, err := fc.Flatten(record, tracker)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

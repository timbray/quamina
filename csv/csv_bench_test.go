//go:build go1.24

package csv

import (
	"testing"
)

func BenchmarkSplitHeader(b *testing.B) {
	headers := [][]byte{
		[]byte("a,b,c"),
		[]byte(`"a","b","c"`),
		[]byte(`"a""""aa",b,c`),
	}
	for _, header := range headers {
		b.Run(string(header), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				splitHeader(',', header)
			}
		})
	}
}

func BenchmarkFlatten(b *testing.B) {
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
			fc, err := NewFlattenRecord(',', []byte("A,B,C"))
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				fc.Flatten(record, tracker)
			}
		})
	}
}

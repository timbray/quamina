package csv_test

import (
	"bytes"
	"cmp"
	gocsv "encoding/csv"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/iotest"

	"quamina.net/go/quamina/v2"
	"quamina.net/go/quamina/v2/csv"
)

func TestFlattenRecordShouldFail(t *testing.T) {
	tests := []struct {
		Name string
		Data string
	}{
		{"Final comma", "aaa,bbb,ccc,"},
		{"Quote on non-quoted field", `a"aa,bbb,ccc`},
		{"One field more", "aaa,bbb,ccc,ddd"},
		{"Many fields more", "aaa,bbb,ccc,ddd,eee,fff"},
		{"One field less", "aaa,bbb"},
		{"Two field less", "aaa"},
		{"Quote not closed", `"aaa","bbb,"ccc"`},
		{"Quote not closed final", `"aaa","bbb","ccc`},

		{"Quoted final comma", `"aaa","bbb","ccc",`},
		{"Quoted one field more", `"aaa","bbb","ccc","ddd"`},
		{"Quoted many fields more", `"aaa","bbb","ccc","ddd","eee","fff"`},
		{"Quoted one field less", `"aaa","bbb"`},
		{"Quoted two field less", `"aaa"`},

		{"Wrong escape", `"aaa","b"""bb","ccc"`},
	}

	for _, tt := range tests {
		header := []byte("A,B,C")
		fc := csv.NewFlattenRecord(',', header)

		t.Run(tt.Name, func(t *testing.T) {
			record := []byte(tt.Data)
			fields, err := fc.Flatten(record, nil)
			if err == nil {
				t.Errorf("should error, got: %v", fields)
			}
		})

	}
}

func TestFlattenRecordCopy(t *testing.T) {
	header := []byte("A,B,C")
	fc := csv.NewFlattenRecord(',', header)
	flattener := fc.Copy()
	fields, err := flattener.Flatten([]byte("a,b,c"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []quamina.Field{
		{Path: []byte("A"), Val: []byte("a")},
		{Path: []byte("B"), Val: []byte("b")},
		{Path: []byte("C"), Val: []byte("c")},
	}
	if !areEqualFields(fields, want) {
		t.Errorf("copy failed")
	}
}

func TestFlattenRecordComma(t *testing.T) {
	header := []byte("A👀B👀C")
	fc := csv.NewFlattenRecord('👀', header)
	fields, err := fc.Flatten([]byte("a👀b👀c"), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []quamina.Field{
		{Path: []byte("A"), Val: []byte("a")},
		{Path: []byte("B"), Val: []byte("b")},
		{Path: []byte("C"), Val: []byte("c")},
	}
	if !areEqualFields(fields, want) {
		t.Errorf("comma failed")
	}
}

func TestFlattenRecord(t *testing.T) {
	tests := []struct {
		Name string
		Data string
		Want []quamina.Field
	}{
		{"Base", "aaa,bbb,ccc",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte("bbb")},
				{Path: []byte("C"), Val: []byte("ccc")},
			},
		},
		{"UTF-8", "a😁a,b😁😁,😁😁😁",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("a😁a")},
				{Path: []byte("B"), Val: []byte("b😁😁")},
				{Path: []byte("C"), Val: []byte("😁😁😁")},
			},
		},
		{"Empty", ",,",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("")},
				{Path: []byte("B"), Val: []byte("")},
				{Path: []byte("C"), Val: []byte("")},
			},
		},
		{"First empty", ",bbb,ccc",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("")},
				{Path: []byte("B"), Val: []byte("bbb")},
				{Path: []byte("C"), Val: []byte("ccc")},
			},
		},
		{"Last empty", "aaa,bbb,",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte("bbb")},
				{Path: []byte("C"), Val: []byte("")},
			},
		},
		{"Quoted last empty", `"aaa","bbb",`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte("bbb")},
				{Path: []byte("C"), Val: []byte("")},
			},
		},
		{"Quoted", `"aaa","bbb","ccc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte("bbb")},
				{Path: []byte("C"), Val: []byte("ccc")},
			},
		},
		{"Quoted and unquoted", `"aaa",bbb,"ccc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte("bbb")},
				{Path: []byte("C"), Val: []byte("ccc")},
			},
		},
		{"Quoted and unquoted final", `"aaa","bbb",ccc`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte("bbb")},
				{Path: []byte("C"), Val: []byte("ccc")},
			},
		},
		{"Quoted with \\n", "\"aaa\",\"b\nbb\",\"ccc\"",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte("b\nbb")},
				{Path: []byte("C"), Val: []byte("ccc")},
			},
		},
		{"Escape quote", `"aaa","b""bb","ccc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte(`b"bb`)},
				{Path: []byte("C"), Val: []byte("ccc")},
			},
		},
		{"Escape quote 2", `"aaa","b""b""b","ccc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte(`b"b"b`)},
				{Path: []byte("C"), Val: []byte("ccc")},
			},
		},
		{"Escape quote last field", `"aaa","bbb","c""cc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("aaa")},
				{Path: []byte("B"), Val: []byte("bbb")},
				{Path: []byte("C"), Val: []byte(`c"cc`)},
			},
		},
	}

	for _, tt := range tests {
		header := []byte("A,B,C")
		fc := csv.NewFlattenRecord(',', header)

		t.Run(tt.Name, func(t *testing.T) {
			record := []byte(tt.Data)
			fields, err := fc.Flatten(record, nil)
			if err != nil {
				t.Error(err)
			}
			if !areEqualFields(fields, tt.Want) {
				t.Errorf("fields:\n%+v\ndifferent from\n%+v\n", fields, tt.Want)
			}
		})
	}
}

func TestAllRecordsOtherParts(t *testing.T) {
	r := iotest.ErrReader(errors.New("fake err"))
	count := 0
	for record, err := range csv.AllRecords(r) {
		if count == 1 {
			count++
			break
		}
		if record != nil {
			t.Error("should return nil record")
		}
		if err == nil {
			t.Error("should return err")
		}
		count++
	}
	if count != 2 {
		// TODO: Should? Or just die?
		t.Error("the iterator should continue after an error")
	}

	data := bytes.NewReader([]byte("aaa,bbb,ccc\nddd,eee,fff\n"))
	for _, _ = range csv.AllRecords(data) {
		// Should stop early without problem.
		break
	}

	data = bytes.NewReader([]byte("\"aaa\",\"b\"bb\",\"ccc\""))
	for _, err := range csv.AllRecords(data) {
		if err == nil {
			t.Error("should error because there is an odd number of quotes")
		}
	}
}

func TestAllRecords(t *testing.T) {
	tests := []struct {
		Name string
		Data string
		Want [][]byte
	}{
		{"Empty record", "aaa,,ccc", [][]byte{[]byte("aaa,,ccc")}},
		{"Empty line", "aaa,bbb,ccc\n\nddd,eee,fff", [][]byte{
			[]byte("aaa,bbb,ccc"),
			[]byte("ddd,eee,fff"),
		}},
		{"One line", "aaa,bbb,ccc", [][]byte{[]byte("aaa,bbb,ccc")}},
		{"One line with \\n", "aaa,bbb,ccc\n", [][]byte{[]byte("aaa,bbb,ccc")}},
		{"One line with \\r\\n", "aaa,bbb,ccc\r\n", [][]byte{[]byte("aaa,bbb,ccc")}},
		{"One line quoted", `"aaa","bbb","ccc"`, [][]byte{[]byte(`"aaa","bbb","ccc"`)}},
		{"One line quoted with \\n", "\"aaa\",\"bbb\",\"ccc\"\n",
			[][]byte{[]byte(`"aaa","bbb","ccc"`)}},
		{"One line quoted with \\r\\n", "\"aaa\",\"bbb\",\"ccc\"\r\n",
			[][]byte{[]byte(`"aaa","bbb","ccc"`)}},
		{"Two lines", "aaa,bbb,ccc\nddd,eee,fff", [][]byte{
			[]byte("aaa,bbb,ccc"),
			[]byte("ddd,eee,fff"),
		}},
		{"Two lines with \n", "aaa,bbb,ccc\nddd,eee,fff\n", [][]byte{
			[]byte("aaa,bbb,ccc"),
			[]byte("ddd,eee,fff"),
		}},
		{"Two lines quoted", "\"aaa\",\"bbb\",\"ccc\"\n\"ddd\",\"eee\",\"fff\"", [][]byte{
			[]byte(`"aaa","bbb","ccc"`),
			[]byte(`"ddd","eee","fff"`),
		}},
		{"With \\n inside quotes", "\"aaa\",\"b\nbb\",\"ccc\"\n\"ddd\",\"eee\",\"fff\"", [][]byte{
			[]byte("\"aaa\",\"b\nbb\",\"ccc\""),
			[]byte(`"ddd","eee","fff"`),
		}},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			r := strings.NewReader(tt.Data)
			i := 0
			for record, err := range csv.AllRecords(r) {
				if err != nil {
					t.Error(err)
				}
				if !bytes.Equal(record, tt.Want[i]) {
					t.Errorf("got %+v want %+v", record, tt.Want)
				}
				i++
			}
		})
	}
}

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

func BenchmarkFlattenWithIter(b *testing.B) {
	tests := []struct {
		Name string
		Data string
	}{
		{"Two lines", "aaa,bbb,ccc\nddd,eee,fff"},
		{"With \\n inside quotes", "\"aaa\",\"b\nbb\",\"ccc\"\n\"ddd\",\"eee\",\"fff\""},
	}

	for _, tt := range tests {
		b.Run(tt.Name, func(b *testing.B) {
			b.ReportAllocs()
			fc := csv.NewFlattenRecord(',', []byte("A,B,C"))
			for b.Loop() {
				r := strings.NewReader(tt.Data)
				for record, err := range csv.AllRecords(r) {
					if err != nil {
						b.Fatal(err)
					}
					fc.Flatten(record, nil)
				}
			}
		})
	}
}

func BenchmarkIter(b *testing.B) {
	tests := []struct {
		Name string
		Data string
	}{
		{"Two lines", "aaa,bbb,ccc\nddd,eee,fff"},
		{"With \\n inside quotes", "\"aaa\",\"b\nbb\",\"ccc\"\n\"ddd\",\"eee\",\"fff\""},
	}

	for _, tt := range tests {
		b.Run(tt.Name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				r := strings.NewReader(tt.Data)
				for range csv.AllRecords(r) {

				}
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

func FuzzFlatten(f *testing.F) {
	testcases := [][3]string{
		{"aaa", "bbb", "ccc"},
		{`"aaa"`, `"b""bb"`, "ccc"},
		{"", "", ""},
	}
	for _, tc := range testcases {
		f.Add(tc[0], tc[1], tc[2])
	}

	fc := csv.NewFlattenRecord(',', []byte("A,B,C"))
	fcSlow := NewFlattenSlowCSVRecord(',', "A,B,C")
	f.Fuzz(func(t *testing.T, s0 string, s1 string, s2 string) {
		s := strings.Join([]string{s0, s1, s2}, ",")
		// TODO: Test with it too.
		// Used because we assume the last \n was already removed.
		s = strings.Replace(s, "\n", "", -1)
		s = strings.Replace(s, "\r", "", -1)

		fs, err := fc.Flatten([]byte(s), nil)
		fsSlow, errSlow := fcSlow.Flatten([]byte(s), nil)
		if errSlow != nil && err == nil {
			t.Fatalf("should error input %q: want: %+v\n got: %+v %+v",
				s, errSlow, fs, err)
		}
		if !areEqualFields(fs, fsSlow) {
			t.Errorf("input: %q want %+v\n got %+v %+v", s, fsSlow, fs, err)
		}
	})
}

func FuzzFlattenIter(f *testing.F) {
	testcases := [][3]string{
		{"aaa", "bbb", "ccc"},
		{`"aaa"`, `"b""bb"`, "ccc"},
		{"", "", ""},
	}
	for _, tc := range testcases {
		f.Add(tc[0], tc[1], tc[2])
	}

	fc := csv.NewFlattenRecord(',', []byte("A,B,C"))
	fcSlow := NewFlattenSlowCSVRecord(',', "A,B,C")
	f.Fuzz(func(t *testing.T, s0 string, s1 string, s2 string) {
		s := strings.Join([]string{s0, s1, s2}, ",")
		for record, err := range csv.AllRecords(strings.NewReader(s)) {
			if err != nil {
				break
			}
			fs, err := fc.Flatten(record, nil)
			fsSlow, errSlow := fcSlow.Flatten(record, nil)
			if errSlow != nil && err == nil {
				t.Errorf("should error input %q: want: %+v\n got: %+v %+v",
					s, errSlow, fs, err)
			}
			if !areEqualFields(fs, fsSlow) {
				t.Errorf("input: %q want %+v\n got %+v %+v", s, fsSlow, fs, err)
			}

		}

	})
}

func areEqualFields(a, b []quamina.Field) bool {
	if len(a) != len(b) {
		return false
	}
	sortFn := func(a, b quamina.Field) int {
		return cmp.Compare(string(a.Path), string(b.Path))
	}
	slices.SortFunc(a, sortFn)
	slices.SortFunc(b, sortFn)
	return reflect.DeepEqual(a, b)
}

type FlattenSlowCSVRecord struct {
	// Comma is the field delimiter.
	// Comma must be a valid rune and must not be \r, \n,
	// or the Unicode replacement character (0xFFFD).
	Comma rune

	// paths contains the names of each record field in order.
	paths []string
}

func NewFlattenSlowCSVRecord(comma rune, header string) *FlattenSlowCSVRecord {
	paths := strings.Split(header, string(comma))
	return &FlattenSlowCSVRecord{Comma: comma, paths: paths}
}

func (fc *FlattenSlowCSVRecord) Copy() quamina.Flattener {
	return &FlattenSlowCSVRecord{
		Comma: fc.Comma,
		paths: slices.Clone(fc.paths),
	}
}

func (fc *FlattenSlowCSVRecord) Flatten(event []byte, tracker quamina.SegmentsTreeTracker) ([]quamina.Field, error) {
	r := gocsv.NewReader(bytes.NewReader(event))
	r.Comma = fc.Comma
	r.ReuseRecord = true
	record, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("invalid event: %w", err)
	}
	if len(record) != len(fc.paths) {
		return nil, fmt.Errorf("event has a diferent number of fields (%d) than header (%d)",
			len(record), len(fc.paths))
	}
	fields := make([]quamina.Field, len(record))
	for i := range record {
		fields[i] = quamina.Field{
			Path:       []byte(fc.paths[i]),
			Val:        []byte(record[i]),
			ArrayTrail: nil,   // TODO: Is this right?
			IsNumber:   false, // TODO: Should parse numbers?
		}
	}

	return fields, nil
}

package csv

import (
	"bytes"
	"cmp"
	gocsv "encoding/csv"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"quamina.net/go/quamina/v2"
)

func TestNewFlattenRecord(t *testing.T) {
	tests := []struct {
		Header  string
		WantErr bool
	}{
		{"a,b,c", false},
		{"aa,bb,cc", false},
		{`"a",b,c`, false},
		{`"a",b,"c"`, false},
		{`"a""aa",b,c`, false},
		{`"a""""aa",b,c`, false},
		{`"""aaa",b,c`, false},
		{`"aaa""",b,c`, false},
		{`aaa,b,"c""cc"`, false},
		{`aaa,b,"""ccc"`, false},
		{`aaa,b,"ccc"""`, false},
		{`"\na\n",b,"c"`, false},
		{`a,b,"\nc\n"`, false},
		{`" ",b,c`, false},

		{`a",b,c`, true},
		{`a,b,c"`, true},
		{`""a",b,c`, true},
		{`"a"",b,c`, true},
		{`a,b,""c"`, true},
		{`a,b,"c""`, true},
		{`"a"a"a",b,c`, true},
		{`"a"""a",b,c`, true},
		{`a,"b,c`, true},
		{`a,b",c`, true},
		{`a,b,"c`, true},
		{`a,,b,c`, true},
		{`a,b,c,`, true},
		{"\na,b,c", true},
		{"a\na,b,c", true},
		{"aa\n,b,c", true},
		{"a,b,\nc", true},
		{"a,b,c\nc", true},
		{"a,b,cc\n", true},
		{"a,b,c,\n", true},
		{`"",b,c`, true},
		{`a,b,""`, true},
	}

	for _, tt := range tests {
		t.Run(tt.Header, func(t *testing.T) {
			_, err := NewFlattenRecord(',', []byte(tt.Header))
			gotErr := false
			if err != nil {
				gotErr = true
			}
			if gotErr != tt.WantErr {
				t.Fatalf("gotErr: %v WantErr: %v", err, tt.WantErr)
			}
		})
	}
}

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
		fc, err := NewFlattenRecord(',', header)
		if err != nil {
			t.Fatal(err)
		}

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
	fc, err := NewFlattenRecord(',', header)
	if err != nil {
		t.Fatal(err)
	}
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
	fc, err := NewFlattenRecord('👀', header)
	if err != nil {
		t.Fatal(err)
	}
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
		fc, err := NewFlattenRecord(',', header)
		if err != nil {
			t.Fatal(err)
		}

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

func FuzzFlatten(f *testing.F) {
	testcases := [][3]string{
		{"aaa", "bbb", "ccc"},
		{`"aaa"`, `"b""bb"`, "ccc"},
		{"", "", ""},
	}
	for _, tc := range testcases {
		f.Add(tc[0], tc[1], tc[2])
	}

	fc, err := NewFlattenRecord(',', []byte("A,B,C"))
	if err != nil {
		f.Fatal(err)
	}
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

// FlattenSlowCSVRecord is used only to test against. It is a slower
// implementation that uses the stdlib csv, it has a higher confiability
// and it's used to compare the results of the faster implementation against it.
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

func isNumberSlow(b []byte) bool {
	_, err := strconv.ParseFloat(string(b), 64)
	return err == nil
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
			ArrayTrail: nil,
			IsNumber:   isNumberSlow([]byte(record[i])),
		}
	}

	return fields, nil
}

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

func TestNewFlattenCSVRecord(t *testing.T) {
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
		{`a,a,c`, true},
	}

	for _, tt := range tests {
		t.Run(tt.Header, func(t *testing.T) {
			_, err := NewFlattenCSVRecord(',', []byte(tt.Header))
			gotErr := err != nil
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
		fc, err := NewFlattenCSVRecord(',', header)
		if err != nil {
			t.Fatal(err)
		}

		tracker := newFakeSegmentsTracker("A", "B", "C")
		t.Run(tt.Name, func(t *testing.T) {
			record := []byte(tt.Data)
			fields, err := fc.Flatten(record, tracker)
			if err == nil {
				t.Errorf("should error, got: %v", fields)
			}
		})
	}
}

func TestFlattenRecordCopy(t *testing.T) {
	header := []byte("A,B,C")
	fc, err := NewFlattenCSVRecord(',', header)
	if err != nil {
		t.Fatal(err)
	}
	flattener := fc.Copy()
	tracker := newFakeSegmentsTracker("A", "B", "C")
	fields, err := flattener.Flatten([]byte("a,b,c"), tracker)
	if err != nil {
		t.Fatal(err)
	}
	want := []quamina.Field{
		{Path: []byte("A"), Val: []byte(`"a"`)},
		{Path: []byte("B"), Val: []byte(`"b"`)},
		{Path: []byte("C"), Val: []byte(`"c"`)},
	}
	if !areEqualFields(fields, want) {
		t.Errorf("copy failed")
	}
}

func TestFlattenRecordComma(t *testing.T) {
	header := []byte("A👀B👀C")
	fc, err := NewFlattenCSVRecord('👀', header)
	if err != nil {
		t.Fatal(err)
	}
	tracker := newFakeSegmentsTracker("A", "B", "C")
	fields, err := fc.Flatten([]byte("a👀b👀c"), tracker)
	if err != nil {
		t.Fatal(err)
	}
	want := []quamina.Field{
		{Path: []byte("A"), Val: []byte(`"a"`)},
		{Path: []byte("B"), Val: []byte(`"b"`)},
		{Path: []byte("C"), Val: []byte(`"c"`)},
	}
	if !areEqualFields(fields, want) {
		t.Errorf("comma failed")
	}

	_, err = NewFlattenCSVRecord('\n', header)
	if err == nil {
		t.Errorf("should reject '\n' as comma")
	}
}

func TestFlattenRecord(t *testing.T) {
	tests := []struct {
		Data string
		Want []quamina.Field
	}{
		{"aaa,bbb,ccc",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{"a😁a,b😁😁,😁😁😁",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"a😁a"`)},
				{Path: []byte("B"), Val: []byte(`"b😁😁"`)},
				{Path: []byte("C"), Val: []byte(`"😁😁😁"`)},
			},
		},
		{",,",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`""`)},
				{Path: []byte("B"), Val: []byte(`""`)},
				{Path: []byte("C"), Val: []byte(`""`)},
			},
		},
		{",bbb,ccc",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`""`)},
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{"aaa,bbb,",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`""`)},
			},
		},
		{`"aaa","bbb",`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`""`)},
			},
		},
		{`"aaa","bbb","ccc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{`"aaa",bbb,"ccc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{`"aaa","bbb",ccc`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{"\"aaa\",\"b\nbb\",\"ccc\"",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("\"aaa\"")},
				{Path: []byte("B"), Val: []byte("\"b\nbb\"")},
				{Path: []byte("C"), Val: []byte("\"ccc\"")},
			},
		},
		{`"aaa","b""bb","ccc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"b"bb"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{`"aaa","b""b""b","ccc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"b"b"b"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{`"aaa","bbb","c""cc"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`"c"cc"`)},
			},
		},
		{"0,10,c",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("0"), IsNumber: true},
				{Path: []byte("B"), Val: []byte("10"), IsNumber: true},
				{Path: []byte("C"), Val: []byte(`"c"`), IsNumber: false},
			},
		},
		{"-0,0.1234,3.14",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("-0"), IsNumber: true},
				{Path: []byte("B"), Val: []byte("0.1234"), IsNumber: true},
				{Path: []byte("C"), Val: []byte("3.14"), IsNumber: true},
			},
		},
		{"1e10,1.5e-4,-1E3",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("1e10"), IsNumber: true},
				{Path: []byte("B"), Val: []byte("1.5e-4"), IsNumber: true},
				{Path: []byte("C"), Val: []byte("-1E3"), IsNumber: true},
			},
		},
		{`"1e+1","-4","30.10"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("1e+1"), IsNumber: true},
				{Path: []byte("B"), Val: []byte("-4"), IsNumber: true},
				{Path: []byte("C"), Val: []byte("30.10"), IsNumber: true},
			},
		},
		{`"0.3x","1Ee10","1e1x"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"0.3x"`), IsNumber: false},
				{Path: []byte("B"), Val: []byte(`"1Ee10"`), IsNumber: false},
				{Path: []byte("C"), Val: []byte(`"1e1x"`), IsNumber: false},
			},
		},
		{`".35","1ee10","--5"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(".35"), IsNumber: true},
				{Path: []byte("B"), Val: []byte(`"1ee10"`), IsNumber: false},
				{Path: []byte("C"), Val: []byte(`"--5"`), IsNumber: false},
			},
		},
		{`"1e-","1e+","1e"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"1e-"`), IsNumber: false},
				{Path: []byte("B"), Val: []byte(`"1e+"`), IsNumber: false},
				{Path: []byte("C"), Val: []byte(`"1e"`), IsNumber: false},
			},
		},
		{`"-","+","e"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"-"`), IsNumber: false},
				{Path: []byte("B"), Val: []byte(`"+"`), IsNumber: false},
				{Path: []byte("C"), Val: []byte(`"e"`), IsNumber: false},
			},
		},
		{`"-.2",".","NAN"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("-.2"), IsNumber: true},
				{Path: []byte("B"), Val: []byte(`"."`), IsNumber: false},
				{Path: []byte("C"), Val: []byte(`"NAN"`), IsNumber: false},
			},
		},
		{`"0.",".0","+0"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte("0."), IsNumber: true},
				{Path: []byte("B"), Val: []byte(".0"), IsNumber: true},
				{Path: []byte("C"), Val: []byte(`"+0"`), IsNumber: false},
			},
		},
		{`"0E","-.","inf"`,
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"0E"`), IsNumber: false},
				{Path: []byte("B"), Val: []byte(`"-."`), IsNumber: false},
				{Path: []byte("C"), Val: []byte(`"inf"`), IsNumber: false},
			},
		},
		{"1a,\"\",1" + strings.Repeat("0", 400),
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"1a"`), IsNumber: false},
				{Path: []byte("B"), Val: []byte(`""`), IsNumber: false},
				{Path: []byte("C"), Val: []byte(`"1` + strings.Repeat("0", 400) + `"`), IsNumber: false},
			},
		},
	}

	for _, tt := range tests {
		header := []byte("A,B,C")
		fc, err := NewFlattenCSVRecord(',', header)
		if err != nil {
			t.Fatal(err)
		}

		tracker := newFakeSegmentsTracker("A", "B", "C")
		t.Run(tt.Data, func(t *testing.T) {
			record := []byte(tt.Data)
			fields, err := fc.Flatten(record, tracker)
			if err != nil {
				t.Error(err)
			}
			if !areEqualFields(fields, tt.Want) {
				t.Errorf("fields:\n%+v\ndifferent from\n%+v\n", fields, tt.Want)
			}
		})
	}
}

func TestFlattenRecordWithQuamina(t *testing.T) {
	header := "A,B,C"
	fc, err := NewFlattenCSVRecord(',', []byte(header))
	if err != nil {
		t.Fatal(err)
	}

	q, err := quamina.New(quamina.WithFlattener(fc))
	if err != nil {
		t.Fatal(err)
	}
	if err := q.AddPattern("p1", `{"C": [10]}`); err != nil {
		t.Fatal(err)
	}

	event := []byte("a,b,10")
	m, err := q.MatchesForEvent(event)
	if err != nil {
		t.Fatalf("should not error")
	}
	if len(m) != 1 {
		t.Fatalf("expected 1 match, got %v", len(m))
	}

	event = []byte("\"hello world\",avocado,10")
	err = q.AddPattern("p2", `{"A": ["hello world"], "B": ["avocado"]}`)
	if err != nil {
		t.Fatal(err)
	}
	m, err = q.MatchesForEvent(event)
	if err != nil {
		t.Fatalf("should not error")
	}
	if len(m) != 2 {
		t.Fatalf("expected 2 match, got %v", len(m))
	}
}

func TestFlattenRecordWithTracker(t *testing.T) {
	tests := []struct {
		Header      string
		TrackFields []string
		Data        string
		Want        []quamina.Field
	}{
		{"A,B,C", []string{"A"}, "aaa,bbb,ccc",
			[]quamina.Field{
				{Path: []byte("A"), Val: []byte(`"aaa"`)},
			},
		},
		{"A,B,C", []string{"B", "C"}, "aaa,bbb,ccc",
			[]quamina.Field{
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{"A,B,C", []string{"B", "C"}, `"aaa","bbb","ccc"`,
			[]quamina.Field{
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("C"), Val: []byte(`"ccc"`)},
			},
		},
		{"\"A\nB\",\"B\",\"A\nC\"", []string{"B", "A\nC"}, "aaa,bbb,ccc",
			[]quamina.Field{
				{Path: []byte("B"), Val: []byte(`"bbb"`)},
				{Path: []byte("A\nC"), Val: []byte(`"ccc"`)},
			},
		},
	}
	for _, tt := range tests {
		name := tt.Header + "_" + strings.Join(tt.TrackFields, ",") + "_" + tt.Data
		t.Run(name, func(t *testing.T) {
			fc, err := NewFlattenCSVRecord(',', []byte(tt.Header))
			if err != nil {
				t.Fatal(err)
			}
			tracker := newFakeSegmentsTracker(tt.TrackFields...)
			fields, err := fc.Flatten([]byte(tt.Data), tracker)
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

	fc, err := NewFlattenCSVRecord(',', []byte("A,B,C"))
	if err != nil {
		f.Fatal(err)
	}
	fcSlow := NewFlattenSlowCSVRecord(',', "A,B,C")
	tracker := newFakeSegmentsTracker("A", "B", "C")
	f.Fuzz(func(t *testing.T, s0 string, s1 string, s2 string) {
		s := strings.Join([]string{s0, s1, s2}, ",")
		// We expect that all '\r' were removed.
		s = strings.ReplaceAll(s, "\r", "")
		// This is to fix the fcSlow that uses a csv.Reader and when
		// it finds a \n it thinks it's a new line.
		s = strings.ReplaceAll(s, "\n", "")

		fs, err := fc.Flatten([]byte(s), tracker)
		fsSlow, errSlow := fcSlow.Flatten([]byte(s), tracker)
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

func slowIsNumber(field []byte) bool {
	f := string(field)
	if len(field) == 0 || field[0] == '+' {
		return false
	}
	if strings.HasPrefix(f, "0x") || strings.HasPrefix(f, "0X") {
		return false
	}
	if strings.Contains(f, "_") {
		return false
	}
	if strings.EqualFold(f, "nan") {
		return false
	}
	if strings.EqualFold(f, "inf") {
		return false
	}
	if strings.EqualFold(f, "+inf") {
		return false
	}
	if strings.EqualFold(f, "-inf") {
		return false
	}
	_, err := strconv.ParseFloat(f, 64)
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
		return nil, fmt.Errorf("event has a different number of fields (%d) than header (%d)",
			len(record), len(fc.paths))
	}
	fields := make([]quamina.Field, len(record))
	for i := range record {
		val := record[i]
		isNum := slowIsNumber([]byte(record[i]))
		if !isNum {
			val = `"` + record[i] + `"`
		}
		fields[i] = quamina.Field{
			Path:       []byte(fc.paths[i]),
			Val:        []byte(val),
			ArrayTrail: nil,
			IsNumber:   isNum,
		}
	}

	return fields, nil
}

type fakeSegmentsTracker struct {
	used map[string]bool
}

func newFakeSegmentsTracker(segmentsUsed ...string) *fakeSegmentsTracker {
	used := make(map[string]bool)
	for _, s := range segmentsUsed {
		used[s] = true
	}
	return &fakeSegmentsTracker{used: used}
}

func (*fakeSegmentsTracker) Get(segment []byte) (quamina.SegmentsTreeTracker, bool) {
	return nil, false
}
func (*fakeSegmentsTracker) IsRoot() bool { return true }

func (t *fakeSegmentsTracker) IsSegmentUsed(segment []byte) bool {
	return t.used[string(segment)]
}

// Unimplemented.
func (*fakeSegmentsTracker) PathForSegment(name []byte) []byte { return nil }
func (*fakeSegmentsTracker) NodesCount() int                   { return -1 }
func (*fakeSegmentsTracker) FieldsCount() int                  { return -1 }
func (*fakeSegmentsTracker) String() string                    { return "unimplemented" }

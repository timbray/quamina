package quamina_test

import (
	"cmp"
	"reflect"
	"slices"
	"testing"

	"quamina.net/go/quamina/v2"
	"quamina.net/go/quamina/v2/csv"
)

func TestCompareFlatteners(t *testing.T) {
	jFlat := quamina.NewJSONFlattener()
	cFlat, err := csv.NewFlattenCSVRecord(',', []byte("a,b,c,d"))
	if err != nil {
		t.Error("cFlat: " + err.Error())
	}

	jsonEvent := []byte(`{"a": 1.2, "b": "x", "c":"y", "d":"-11"}`)
	csvRecord := []byte(`1.2,x,"y","-11"`)
	tracker := quamina.NewSegmentsIndex("a", "b", "c", "d")
	jFields, err := jFlat.Flatten(jsonEvent, tracker)
	if err != nil {
		t.Error("jFlatten: " + err.Error())
	}
	cFields, err := cFlat.Flatten(csvRecord, tracker)
	if err != nil {
		t.Error("cFlatten: " + err.Error())
	}
	if !areEqualFields(cFields, jFields) {
		t.Errorf("fields:\n%+v\ndifferent from\n%+v\n", cFields, jFields)
	}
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

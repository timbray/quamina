package csv

import (
	"bytes"
	"errors"
	"fmt"
	"unicode/utf8"

	"quamina.net/go/quamina/v2"
)

// FlattenRecord is used to flatten CSV records, it's inteded to be used
// with the [AllRecords] iterator.
type FlattenRecord struct {
	// comma is the field delimiter.
	// Comma must be a valid rune and must not be \r, \n,
	// or the Unicode replacement character (0xFFFD).
	comma rune

	// commaLen is the length of the comma, we accept a rune and a
	// rune can have a lenght >= 1.
	commaLen int

	// paths contains the names of each record field in order.
	paths [][]byte

	// field is the index of the field being processed.
	field  int
	fields []quamina.Field
}

// NewFlattenRecords returns a [quamina.Flattener] for CSV records, it does
// not flatten a CSV file it only flatten a record (line).
// The comma is the separator used in the CSV record and the header is used
// to know how many fields expect and to match against them.
//
// The FlattenRecord is intended to be used with the [AllRecords] iterator.
func NewFlattenRecord(comma rune, header []byte) *FlattenRecord {
	// TODO: two fields with the same name?
	// TODO: Should we use a smarter split that can check for '"' and
	// other tricks?
	// TODO: validate comma here and return type, err ?
	paths := bytes.Split(header, []byte(string(comma)))
	return &FlattenRecord{
		comma:    comma,
		commaLen: utf8.RuneLen(comma),
		paths:    paths,
		fields:   make([]quamina.Field, len(paths)),
	}
}

// Copy implements the [quamina.Flattener] interface.
func (fc *FlattenRecord) Copy() quamina.Flattener {
	return &FlattenRecord{
		comma:    fc.comma,
		commaLen: fc.commaLen,
		paths:    fc.paths,
		fields:   make([]quamina.Field, len(fc.paths)),
	}
}

func (fc *FlattenRecord) reset() {
	fc.field = 0
}

func validateNonQuotedField(f []byte) error {
	if bytes.ContainsRune(f, '"') {
		return errors.New(`bare " in non-quoted-field`)
	}
	return nil
}

// Flatten implements the Flattener interface. It assumes that the event is immutable - if you modify the event
// bytes while the matcher is running, grave disorder will ensue.
func (fc *FlattenRecord) Flatten(event []byte, _ quamina.SegmentsTreeTracker) ([]quamina.Field, error) {
	fc.reset()

	// TODO: Could tracker be used to check if all fields after N can be ignored?
	// Is this safe or do we need to check if they are valid fields?

parseField:
	for fc.field < len(fc.paths) {
		if len(event) == 0 || event[0] != '"' {
			// Non-quoted field.
			end := bytes.IndexRune(event, fc.comma)
			if end < 0 {
				if fc.field == len(fc.paths)-1 { // Last field.
					end = len(event)
				} else { // Less fields than expected.
					return nil, fmt.Errorf("FlattenRecord: expected %d fields, got %d",
						len(fc.paths), fc.field+1)
				}
			}
			val := event[:end]
			if err := validateNonQuotedField(val); err != nil {
				return nil, err
			}
			fc.fields[fc.field] = quamina.Field{
				Path:       fc.paths[fc.field],
				Val:        val,
				ArrayTrail: nil,
				IsNumber:   false, // TODO: parse number?
			}
			event = event[end:]
			fc.field++

			if len(event) != 0 { // Only the last field will be == 0.
				if fc.field == len(fc.paths) {
					return nil, errors.New("FlattenRecord: record with more fields than expected")
				}
				event = event[fc.commaLen:]
			}
		} else {
			// Quoted field.
			event = event[1:] // Skip '"'.

			var fieldBuffer []byte
			for {
				i := bytes.IndexByte(event, '"')
				if i < 0 {
					return nil, errors.New("FlattenRecord: invalid record")
				}
				switch r, size := utf8.DecodeRune(event[i+1:]); {
				case r == '"':
					// "" sequence (escape quote).
					// Append the text + one '"'.
					fieldBuffer = append(fieldBuffer, event[:i+1]...)
					// skip text""
					event = event[i+2:]

				case r == fc.comma || size == 0:
					// `",` sequence (end of field).
					// end of sequence (end of last field).
					val := event[:i]
					if len(fieldBuffer) != 0 {
						fieldBuffer = append(fieldBuffer, event[:i]...)
						val = fieldBuffer
					}
					fc.fields[fc.field] = quamina.Field{
						Path: fc.paths[fc.field],
						Val:  val,
					}
					fc.field++

					if r == fc.comma {
						if fc.field == len(fc.paths) {
							// This should be the last field, but we found a comma.
							return nil, errors.New("FlattenRecord: record with more fields than expected")
						}
						// This is not the last field, consume the event
						// and keep processing.
						// skip text",
						event = event[i+1+fc.commaLen:]
					} else if fc.field < len(fc.paths) {
						// We found no comma, so this should be the last field.
						return nil, errors.New("FlattenRecord: record with less fields than expected")
					}
					// Continue the outer loop, if the field was the last one
					// the loop check will end the loop.
					continue parseField
				default:
					// `"*` sequence.
					return nil, errors.New("FlattenRecord: invalid non-escaped quote")
				}
			}
		}
	}

	return fc.fields, nil
}

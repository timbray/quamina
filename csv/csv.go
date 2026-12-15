package csv

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"unicode/utf8"

	"quamina.net/go/quamina/v2"
)

// FlattenCSVRecord is used to flatten CSV records.
type FlattenCSVRecord struct {
	// comma is the field delimiter.
	// Comma must be a valid rune and must not be \r, \n,
	// or the Unicode replacement character (0xFFFD).
	comma rune

	// commaLen is the length of the comma, we accept a rune and a
	// rune can have a length >= 1.
	commaLen int

	// paths contains the names of each record field in order.
	paths [][]byte

	// field is the index of the field being processed.
	field int

	// buffers are used to avoid allocations when quoting fields.
	buffers []*bytes.Buffer

	// fields is a pre-allocated slice used to return the flatten
	// fields.
	fields []quamina.Field
}

// NewFlattenCSVRecord returns a [quamina.Flattener] for CSV records, it does
// not flatten a CSV file, it only flatten a record (line).
// The comma is the separator used in the CSV record and the header is used
// to know how many fields are expect and to match against them.
//
// The FlattenRecord expects that the records does not have the trailling '\n'
// and to have no '\r'.
func NewFlattenCSVRecord(comma rune, header []byte) (*FlattenCSVRecord, error) {
	if !validComma(comma) {
		return nil, errors.New("invalid comma")
	}
	paths, err := splitHeader(comma, header)
	if err != nil {
		return nil, err
	}
	if err := validatePaths(paths); err != nil {
		return nil, err
	}
	buffers := make([]*bytes.Buffer, len(paths))
	for i := range buffers {
		buffers[i] = new(bytes.Buffer)
	}
	return &FlattenCSVRecord{
		comma:    comma,
		commaLen: utf8.RuneLen(comma),
		paths:    paths,
		buffers:  buffers,
		fields:   make([]quamina.Field, len(paths)),
	}, nil
}

func splitHeader(comma rune, header []byte) ([][]byte, error) {
	paths := make([][]byte, 0, 8)
	commaLen := utf8.RuneLen(comma)

parseField:
	for {
		if len(header) == 0 || header[0] != '"' { // Non-quoted field.
			end := bytes.IndexRune(header, comma)
			if end < 0 { // Last field.
				end = len(header)
			}
			val := header[:end]
			if err := validateNonQuotedField(val); err != nil {
				return nil, err
			}
			paths = append(paths, val)
			header = header[end:]

			if len(header) == 0 {
				return paths, nil
			}
			header = header[commaLen:]
		} else { // Quoted field.
			header = header[1:] // Skip '"'.
			var fieldBuffer []byte
			for {
				i := bytes.IndexByte(header, '"')
				if i < 0 {
					return nil, errors.New("header: record missing end-quote")
				}
				switch r, size := utf8.DecodeRune(header[i+1:]); {
				case r == '"':
					// "" sequence (escape quote).
					// Append the text + one '"'.
					fieldBuffer = append(fieldBuffer, header[:i+1]...)
					// skip text""
					header = header[i+2:]
				case r == comma || size == 0:
					// `",` sequence (end of field).
					// end of sequence (end of last field).
					val := header[:i]
					if len(fieldBuffer) != 0 {
						fieldBuffer = append(fieldBuffer, header[:i]...)
						val = fieldBuffer
					}
					paths = append(paths, val)
					if size == 0 {
						return paths, nil
					} else {
						header = header[i+1+commaLen:]
					}

					continue parseField

				default:
					// `"*` sequence.
					return nil, errors.New("header: invalid non-escaped quote")
				}
			}
		}
	}
}

func validComma(r rune) bool {
	return r != 0 && r != '"' && r != '\r' && r != '\n' &&
		utf8.ValidRune(r) && r != utf8.RuneError
}

// validatePaths checks if the paths (header fields) are not empty
// and that there is no repeated path.
func validatePaths(paths [][]byte) error {
	m := make(map[string]bool, len(paths))
	for _, path := range paths {
		s := string(path)
		if len(s) == 0 {
			return errors.New("header: field cannot have 0 length")
		}
		if _, exist := m[s]; exist {
			return errors.New("header: contains two fields with the same name")
		}
		m[s] = true
	}
	return nil
}

// Copy implements the [quamina.Flattener] interface.
func (fc *FlattenCSVRecord) Copy() quamina.Flattener {
	buffers := make([]*bytes.Buffer, len(fc.paths))
	for i := range buffers {
		buffers[i] = new(bytes.Buffer)
	}
	return &FlattenCSVRecord{
		comma:    fc.comma,
		commaLen: fc.commaLen,
		paths:    fc.paths,
		buffers:  buffers,
		fields:   make([]quamina.Field, len(fc.paths)),
	}
}

func validateNonQuotedField(f []byte) error {
	if bytes.ContainsRune(f, '\n') {
		return errors.New("contains \n in non-quoted field")
	}
	if bytes.ContainsRune(f, '"') {
		return errors.New(`bare " in non-quoted field`)
	}
	return nil
}

type numberState int

const (
	numberStartState numberState = iota
	numberAfterInitialMinus
	numberIntegralPartState
	numberFracState
	numberAfterEState
	numberExpState
)

func isNumber(field []byte) bool {
	if len(field) == 0 {
		return false
	}

	hasE := false
	state := numberStartState
	// Range over bytes because a number must be 100% ASCII.
	for i := 0; i < len(field); i++ {
		ch := field[i]
		switch state {
		case numberStartState:
			switch ch {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				state = numberIntegralPartState
			case '-':
				state = numberAfterInitialMinus
			case '.':
				// Reject ".".
				if i == len(field)-1 {
					return false
				}
				state = numberFracState
			default:
				return false
			}
		case numberAfterInitialMinus:
			switch ch {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				state = numberIntegralPartState
			case '.':
				// Reject "-.".
				if i == len(field)-1 {
					return false
				}
				state = numberFracState
			default:
				return false
			}
		case numberIntegralPartState:
			switch ch {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				// no-op
			case '.':
				state = numberFracState
			case 'e', 'E':
				hasE = true
				state = numberAfterEState
			default:
				return false
			}
		case numberFracState:
			switch ch {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				// no-op
			case 'e', 'E':
				hasE = true
				state = numberAfterEState
			default:
				return false
			}
		case numberAfterEState:
			switch ch {
			case '+', '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				state = numberExpState
			default:
				return false
			}
		case numberExpState:
			switch ch {
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				// no-op
			default:
				return false
			}
		}
	}
	last := field[len(field)-1]
	if last == '-' || last == '+' || last == 'e' || last == 'E' {
		return false
	}
	// Slow path to ensure that big numbers fit in a float64.
	if len(field) > 18 || hasE {
		_, err := strconv.ParseFloat(string(field), 64)
		if err != nil {
			return false
		}
	}

	return true
}

func (fc *FlattenCSVRecord) quote(v []byte) []byte {
	buf := fc.buffers[fc.field]
	buf.WriteByte('"')
	buf.Write(v)
	buf.WriteByte('"')
	return buf.Bytes()
}

func (fc *FlattenCSVRecord) reset() {
	fc.field = 0
	fc.fields = fc.fields[:0]
	for i := range fc.buffers {
		fc.buffers[i].Reset()
	}
}

// Flatten implements the Flattener interface. It assumes that the event is immutable - if you modify the event
// bytes while the matcher is running, grave disorder will ensue.
func (fc *FlattenCSVRecord) Flatten(event []byte, tracker quamina.SegmentsTreeTracker) ([]quamina.Field, error) {
	fc.reset()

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
			if tracker.IsSegmentUsed(fc.paths[fc.field]) {
				isNum := isNumber(val)
				if !isNum {
					val = fc.quote(val)
				}
				f := quamina.Field{
					Path:       fc.paths[fc.field],
					Val:        val,
					ArrayTrail: nil,
					IsNumber:   isNum,
				}
				fc.fields = append(fc.fields, f)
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
			skipFirstQuote := true

			fieldBuffer := fc.buffers[fc.field]
			// Walk the event searching for double quotes ('"').
			// In the first iteration we skip the first quote that is the one that
			// defines this is a quoted field.
			// We search for the '"' because every valid rune can be accept by a quoted
			// field except a single '"'.
			// The valid options after we found a '"' are:
			// 1. The next rune is another '"' - this is a escaped quote.
			// 2. The next rune is a ',' - this is the end of the field and the field is
			//    not the record's last field.
			// 3. The size of the next rune == 0 - this means end of the slice and then
			// 	  end of the last field.
			for {
				quotePos := 0
				if skipFirstQuote {
					quotePos = bytes.IndexByte(event[1:], '"')
					// If the next quote is found sum the offset of the starting quote,
					// else keep it as -1 to return the correct error.
					if quotePos >= 0 {
						quotePos++
					}
					skipFirstQuote = false
				} else {
					quotePos = bytes.IndexByte(event, '"')
				}
				if quotePos < 0 {
					return nil, errors.New("FlattenRecord: record missing end-quote")
				}
				switch r, size := utf8.DecodeRune(event[quotePos+1:]); {
				case r == '"':
					// "" sequence (escape quote).

					// Avoid allocation for non-used paths.
					if tracker.IsSegmentUsed(fc.paths[fc.field]) {
						// Append the text + one '"'.
						fieldBuffer.Write(event[:quotePos+1])
					}
					// skip text""
					event = event[quotePos+2:]

				case r == fc.comma || size == 0:
					// `",` sequence (end of field).
					// end of sequence (end of last field).

					if tracker.IsSegmentUsed(fc.paths[fc.field]) {
						val := event[:quotePos+1] // i + len('"').
						// We check the fieldBuffer length to see if it was used, if the
						// length != 0 means we escaped some '"' and now need to copy
						// everything after the escape until the end. Notice that when we escaped
						// the event was re-sliced.
						// If length == zero use the val as is above, we didn't escaped anything.
						if fieldBuffer.Len() != 0 {
							fieldBuffer.Write(event[:quotePos+1])
							val = fieldBuffer.Bytes()
						}
						f := quamina.Field{
							Path:       fc.paths[fc.field],
							Val:        val,
							ArrayTrail: nil,
							IsNumber:   false,
						}
						fc.fields = append(fc.fields, f)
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
						event = event[quotePos+1+fc.commaLen:]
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

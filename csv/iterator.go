package csv

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"iter"
)

// AllRecords iterates trough a CSV file and returns each record
// or an error. The iterator removes any '\r' and the final '\n' of each record.
//
// The record is only valid until the next iteration.
func AllRecords(rd io.Reader) iter.Seq2[[]byte, error] {
	return func(yield func(record []byte, err error) bool) {
		r := bufio.NewReader(rd)
		buf := new(bytes.Buffer)
		useBuffer := false
		quotes := 0

		for {
			line, err := r.ReadSlice('\n')
			if err != nil && err != io.EOF {
				if !yield(nil, err) {
					return
				}
				continue
			}

			quotes += bytes.Count(line, []byte{'"'})
			// An odd number of quotes means an incomplete record, keep reading.
			// This occurs when there is a \n inside quotes.
			if quotes%2 != 0 {
				if err == io.EOF {
					yield(nil, errors.New("incomplete record"))
					return
				}
				if !useBuffer {
					// Buffer is dirty from previous use.
					buf.Reset()
				}
				useBuffer = true
				buf.Write(line)
				continue
			}

			record := line
			if useBuffer {
				buf.Write(line)
				record = buf.Bytes()
				useBuffer = false
				quotes = 0
			}

			// Remove \r to match Go stdlib.
			if bytes.Contains(record, []byte{'\r'}) {
				record = bytes.Replace(record, []byte{'\r'}, []byte{}, -1)
			}
			record = bytes.TrimSuffix(record, []byte{'\n'})
			if len(record) > 0 {
				if !yield(record, nil) {
					return
				}
			}
			if err == io.EOF {
				return
			}
		}
	}
}

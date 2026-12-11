# CSV Flattener

The `NewFlattenCSVRecord` accepts a comma and a header.

The comma is a field delimiter. It must be a valid rune and not be '\r',
'\n' or the Unicode replacement character (0xFFFD).

The header cannot contain repeated fields and cannot have 0 length fields.

The Flatten function expect that the event (CSV record) passed does not have 
the trailling '\n' and to have no '\r'.

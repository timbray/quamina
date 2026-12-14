# Quamina

[![Latest Release](https://img.shields.io/github/release/timbray/quamina.svg?logo=github&style=flat-square)](https://github.com/timbray/quamina/releases/latest)
[![Tests](https://github.com/timbray/quamina/actions/workflows/go-unit-tests.yaml/badge.svg)](https://github.com/timbray/quamina/actions/workflows/go-unit-tests.yaml)
[![codecov](https://codecov.io/gh/timbray/quamina/branch/main/graph/badge.svg?token=TC7MW723JO)](https://codecov.io/gh/timbray/quamina)
[![timbray/quamina](https://img.shields.io/github/go-mod/go-version/timbray/quamina)](https://github.com/timbray/quamina)
[![Go Reference](https://pkg.go.dev/badge/quamina.net/go/quamina/v2.svg)](https://pkg.go.dev/quamina.net/go/quamina/v2)
[![0 dependencies!](https://0dependencies.dev/0dependencies.svg)](https://0dependencies.dev)

### Fast pattern-matching library

**Quamina** implements a data type with APIs to
create an instance and add multiple **Patterns** to it,
and then query data objects called **Events** to
discover which of the Patterns match
the fields in the Event. In typical cases, Quamina
can match millions of Events per second, even with
many Patterns added to the instance.

Quamina has no run-time dependencies beyond built-in Go libraries.

Quamina [welcomes contributions](CONTRIBUTING.md).

### Status

This is version 2.0.1 of Quamina. In future, the API will be changed only additively.

Note that we have documented more APIs than are actually
fully implemented, with the intent of showing direction.

### Patterns

Consider the following JSON Event, taken from the example
in RFC 8259:

```json
{
  "Image": {
    "Width":  800,
    "Height": 600,
    "Title":  "View from 15th Floor",
    "Thumbnail": {
      "Url":    "http://www.example.com/image/481989943",
      "Height": 125,
      "Width":  100
    },
    "Animated" : false,
    "IDs": [116, 943, 234, 38793]
  }
}
```

The following Patterns would match it:
```json
{"Image": {"Width": [800]}}
```
```json
{
  "Image": {
    "Animated": [ false ],
    "Thumbnail": {
      "Height": [ 125 ]
    },
    "IDs": [ 943 ]
  }
}
```
```json
{"Image": { "Title": [ { "exists": true } ] } }
```
```json
{
  "Image":  {
    "Width": [800],
    "Title": [ { "exists": true } ],
    "Animated": [ false ]
  }
}
```
```json
{"Image": { "Width": [800], "IDs": [ { "exists": true } ] } }
```
```json
{"Foo": [ { "exists": false } ] }
```
```json
{ "Image": { "Thumbnail": { "Url": [ { "wildcard": "*9943" } ] } } }
```
```json
{ "Image": { "Thumbnail": { "Url": [ { "wildcard": "https://www.example.*/*9943" } ] } } }
```
```json
{ "Image": { "Title": [ {"anything-but":  ["Pikachu", "Eevee"] } ] } }
```
```json
{ "Image": { "Thumbnail": { "Url": [ "a", { "prefix": "https:" } ] } } } 
```
```json
{ "Image": { "Title": [ { "equals-ignore-case": "VIEW FROM 15th FLOOR" } ] } }
```
```json
{ "Image": { "Title": [ { "regexp": "View .... [0-9][0-9][rtn][dh] Floor" } ] } }
```
```json
{ "Image": { "Title": [ { "regexp": "(View)?( down)? from 15th (Floor|Storey)" } ] } }
```
```json
{ "Image": { "Thumbnail": { "Url": [ "a", { "regexp": "https://www.example.com/[^0-9/]+/[1-9]+" } ] } } } 
```
```json
{ "Image": { "Title": [ { "regexp": "[~p{L}~p{Zs}~p{Nd}]*" } ] } }
```

The syntax and semantics of Patterns are fully specified
in [Patterns in Quamina](PATTERNS.md).

The structure of a Pattern, in terms of field names
and nesting, must be the same as the structure of the Event
to be matched. The field values are always given
as an array; if any element of the array matches
the value in the Event, the match is good. If the
field in the Event is array-valued, matching is true
if the intersection of the arrays is non-empty.

Fields which are not mentioned in the Pattern will
be assumed to match, but all fields mentioned must match. So the
semantics are effectively an OR on each field's values,
but an AND on the field names.

The `"exists":true` and `"exists":false` patterns
have corner cases; details are covered in
[Patterns in Quamina](PATTERNS.md).

## Flattening and Matching

The first step in finding matches for an Event is
“flattening” it, which is to say turning it
into a list of pathname/value pairs called Fields. Quamina
defines a `Flattener` interface type and has built-in
Flatteners for JSON and CSV.

Note that should you wish to process Events
in a format other than JSON or CSV, you can implement
the `Flattener` interface yourself.

## CSV

Quamina events may be encoded in CSV. The fields are positional
and are referred to by names which one would normally expect to
find in the “header” on the first line of the spreadsheet that
sourced the CSV. Normally one would call `csv.NewFlattenCSVRecord`
to specify the list of headers and column separator, yielding a
CSV Flattener, then to get a Quamina instance which uses that
flattener, one would call `quamina.New(quamina.WithFlattener(newFlattenCSVRecordOutput))`.

Since CSV does not support nesting, all the patterns would be of the form:

```json
{"header-name":  [patterns-go-here]}
```

## Data Errors
**Note**: Both Patterns and Events are required to be
RFC 8259-conforming JSON. In particular, field names and
values in both Patterns and Events must be valid UTF-8.
Unescaped characters smaller than 0x1F (illegal per JSON),
and bytes with value greater than 0XF4 (can't occur
in correctly composed UTF-8) are rejected by the APIs.

In some cases, JSON errors in Events may not be caught by
the Matching APIs. The Flattener works hard to avoid processing
areas of the Event that cannot match any of the provided
Patterns and, in skipping over them, may miss certain errors.

## APIs
### Control APIs
```go
func New(opts ...Option) (*Quamina, error)

func WithMediaType(mediaType string) Option
func WithFlattener(f Flattener) Option
func WithPatternDeletion(b bool) Option
func WithPatternStorage(ps LivePatternsState) Option
```
For example:

```go
q, err := quamina.New(quamina.WithMediaType("application/json"))
```
The meanings of the `Option` functions are:

`WithMediaType`: In the future, Quamina will support
Events not just in JSON but in other formats such as
Avro, Protobufs, and so on. This option will make sure
to invoke the correct Flattener. At the moment, the only
supported value is `application/json`, the default.

`WithFlattener`: Requests that Quamina flatten Events with
the provided (presumably user-written) Flattener.

`WithPatternDeletion`: If true, arranges that Quamina
allows Patterns to be deleted from an instance. This is
not free; it can incur extra costs in memory and
occasional stop-the-world Quamina rebuilds. (We plan
to improve this.)

`WithPatternStorage`: If you provide an argument that
supports the `LivePatternsState` API, Quamina will
use it to maintain a list of which Patterns have currently
been added but not deleted. This could be useful if you
wanted to rebuild Quamina instances for sharded
processing or after a system failure. ***Note: Not
yet implemented.***

### Comfort vs Speed

```go
func (q *Quamina) SetMatcherBuildMode(mode MatcherBuildMode)
func (q *Quamina) GetMatcherBuildMode() MatcherBuildMode
```
There are two Matcher Build Modes, `BuiltForComfort` and `BuiltForSpeed`.  The mode controls the
behavior of the `AddPattern()` API. When in the default `BuiltForComfort` mode, adding Patterns
which include wildcards and regexps will result in `MatchesForEvent()` performance that declines
roughly linearly as a function of the number of such Patterns added.

When `AddPattern()` is in `BuiltForSpeed` mode, adding such Patterns results in `MatchesForEvent()`
performance that is only weakly related to the number of Patterns added and in practice is much 
faster. However, certain combinations of such Patterns can result in explosive growth of the size of the Matcher
and `AddPattern()` latency.  This can be as bad as O(2**N) in the number of Patterns. The use of the 
`GetMatcherStats()` API is advised to investigate the effects of the combination of this setting with
an app's typical usage of `AddPattern()` in production.

Thanks to [Willie Dixon](https://www.youtube.com/watch?v=UfnctFIh9aE).

### Matcher Statistics

Certain combinations of regular-expression and wildcard Patterns, and the current Matcher 
Build Mode, can cause Quamina's memory structures to grow excessively large and slow 
down `AddPattern()` calls. The slowdown can be related to the size of the matcher data
structures, in some cases linearly.

```go
func (q *Quamina) GetMatcherStats() map[string]float64
```
The return value is a map with string keys to allow for the addition of metrics in
the future, should they be found useful. At the moment, the only metric known to be valuable 
is the total amount of memory, in bytes, used in the Event-matching data structure; the 
map key is “bytes”.

This API may produce incorrect results if run while `AddPattern()` calls are in progress. 

### Data APIs

```go
func (q *Quamina) AddPattern(x X, patternJSON string) error
```
The first argument identifies the Pattern and will be
returned by Quamina when asked to match against Events.
X is defined as `any`. However, the type of the X value
must support the `==` and `!=` operations.

The Pattern is provided in the second argument string which
must be a JSON object as exemplified above in this document.

The `error` return is used to signal either invalid Pattern
structure, which could be bad UTF-8 or malformed JSON
or leaf values which are not provided as arrays, or that
this Pattern was sufficiently large or deeply nested that 
building the matcher structures caused a memory exception.

As many Patterns as desired can be added to a Quamina
instance. More than one Pattern can be added with the
same `X` identifier.

The `AddPattern` call is single-threaded; if multiple
threads call it, they will block and execute sequentially.
```go
func (q *Quamina) DeletePatterns(x X) error
```
After calling this API, no list of matches from
`AddPattern` will include the `X` value specified
in the argument.

The `error` return value is nil unless there was an
internal failure of Quamina’s storage system.
```go
func (q *Quamina) MatchesForEvent(event []byte) ([]X, error)
```
The `error` return value is nil unless there was an
error in the encoding of the Event, or it
was sufficiently large or deeply nested that
processing it caused a memory exception

The `[]X` return slice may be empty if none of the Patterns
match the provided Event.

In the `quamina/csv` package:

```go
func NewFlattenCSVRecord(comma rune, header []byte) (*FlattenCSVRecord, error)
```

The comma is a field delimiter. It must be a valid rune and not be '\r',
'\n' or the Unicode replacement character (0xFFFD).

The header cannot contain repeated fields and cannot have zero-length fields.

The CSV Flattener expects that the event (CSV record) has no trailing newlines,
i.e. does not end with any combination of `\n` and `\r`.

### Concurrency

A single Quamina instance can not safely be used by
multiple goroutines at the same time. However, the
underlying data structure is designed for concurrent
access and the `Copy` API is provided to support this.

```go
func (q *Quamina) Copy() *Quamina
```

This generates a copy of the target instance. Such
copies may safely run in parallel in different
goroutines executing any combination of
`MatchesForEvent()`, `AddPattern()`, `GetMatcherStats()` and
`DeletePattern()` calls. There is a significant
performance penalty if a high proportion of these
calls are `AddPattern()`.

Note that a freshly created or copied Quamina instance exhibits “warm-up” behavior,
i.e. the performance of `MatchesForEvent()` improves
slightly upon repeated calls, especially over the
first few calls. The conclusion is that, for maximum efficiency, once
you’ve created a Quamina instance, whether through
`New()` or `Copy()`, keep it around and run as many
Events through it as is practical.

### `AddPattern()` Performance

Tens of thousands of Patterns per second can usually
be added to a Quamina instance; the in-memory data structure will
become larger, but not unreasonably so. The amount of
available memory is the only significant limit to the
number of patterns an instance can carry.

If the Patterns being added include neither “wildcard” nor “regexp” flavors,
the performance is only moderately affected by the number added. 
However, the addition of wildcard or regexp Patterns will cause a
slowdown in the `AddPattern()` call which is slightly worse than
linear, increasing at about the same rate as
the size of the Pattern-matching data structures; that size
can be queried using the `GetMatcherStats()` API.

### `MatchesForEvent()` Performance (no regexp)

The following discussion covers Patterns which do not include `regexp`
or `wildcard` or `shellstyle` matchers.

I used to say that the performance of
`MatchesForEvent` was O(1) in the number of
Patterns. That’s probably a reasonable way to think
about it, because it’s *almost* right.

To be correct, the performance is a little worse than
O(N) where N is the average number of unique fields in an
event that are used in one or more Patterns that have been
added to the Quamina instance.

For example, suppose you have a list of 50,000 words, and
you add a Pattern for each, of the form:
```json
{"word": ["one of the words"]}
```
The performance in matching events should be about the same
for one word or 50,000, with some marginal loss following on
growth in the size of the necessary data structures.

However, adding another pattern that looks like the
following, in the case that the Events have a top-level
`number` field, would decrease the performance noticeably:
```json
{"number": [11, 22, 33]}
```
After that, adding a few thousand more `"number"` patterns shouldn’t
decrease the performance observably.

A word of explanation: Quamina compiles the Patterns into a
somewhat-decorated automaton and uses that to find matches in
Events. For Quamina to work, the incoming Events must be flattened
into a list of pathname/value pairs and sorted. This process
exceeds 50% of execution time, and is optimized by discarding
any fields that do not appear in one or more of the Patterns
added to Quamina. This code is optimized and in many cases
can avoid processing every byte of the event. It’s complicated.

Once the list of fields which might match a Pattern is
extracted, the cost of traversing the automaton
is linear in the number of fields left after discarding.

So, adding a new Pattern that only mentions fields which are
already mentioned in previous Patterns is effectively free,
i.e. O(1) in terms of run-time performance.

### Performance with regular expressions

The use of Patterns with `regexp` or `shellstyle` or `wildcard` can
cause significant slowdowns in the performance of
`MatchesForEvent()`.  The slowdown is slightly worse than linear and
is very similar to the increase in the total memory used by the Pattern-matching
data structures. The amount of total memory can be retrieved using
the `GetMatcherStats()` API.

The performance of `MatchesForEvent()` in this situation can be improved
dramatically by putting Quamina in `BuiltForSpeed` build mode.  The cost of doing
this is paid in worse `AddPattern()` performance and is not really an issue
until you get into hundreds of such patterns.

### Compiling for specific architectures

Go compiles with [default CPU capabilities](https://go.dev/wiki/MinimumRequirements)
for each architecture. In particular, its [AMD64](https://go.dev/wiki/MinimumRequirements#amd64)
defaults are quite conservative. Changing this default can yield up to 10% improvements
with no code changes, if you know the target machines' capabilities.

AMD64 test machine: AMD Threadripper 2920X machine with 64GB of RAM. Tested level v1 vs v3. The performance improvements were benchmark-dependent, so it's best to check it on your own workload.

No significant improvements have been measured by adjusting the [ARM64](https://go.dev/wiki/MinimumRequirements#arm64) defaults.

ARM64 test machines: various Apple Silicon chips, M1 Ultra to M5.

### Further documentation

There is a series of blog posts entitled
[Quamina Diary](https://www.tbray.org/ongoing/What/Technology/Quamina%20Diary/)
that provides a detailed discussion of the design decisions
at a length unsuitable for in-code comments.

### Memory Budgets

The `SetMemoryBudget()` and `GetMemoryBudget()` APIs are deprecated. As implemented
they were too expensive and occasionally nondeterministic.

### Name

From Wikipedia: Quamina Gladstone (1778 – 16 September
1823), most often referred to simply as Quamina, was a
Guyanese slave from Africa and father of Jack Gladstone.
He and his son were involved in the Demerara rebellion
of 1823, one of the largest slave revolts in the British
colonies before slavery was abolished.

### Credits

@timbray: v0.0 and patches.

@jsmorph: [Pruner](README-pruner.md) and concurrency testing.

@embano1: CI/CD and project structure.

@yosiat: Flattening optimization.

@arnehormann: Compact high-precision number representation.

@sayrer: Generation and curation of AI-based optimizations.

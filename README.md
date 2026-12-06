# Gokoda ids

**Gokoda** = **Go** + **okada**, the motorbike taxi that gets you anywhere in Salone (Sierra Leone): quick, light, and through any traffic.

`github.com/gokoda/ids` makes sortable, URL-safe IDs with a type prefix, such as `emp_01JF8Z3K6V0M2T7QW9XB4N5C8D`. No dependencies.

```sh
go get github.com/gokoda/ids
```

## Quick start

```go
id := ids.New("emp")                       // "emp_01JF8Z3K6V0M2T7QW9XB4N5C8D"
alt := ids.New("emp", ids.Hyphen)          // "emp-01JF8Z3K6V0M2T7QW9XB4N5C8D"

if err := ids.Check(req.ID, "emp"); err != nil {
	return err                                // wrong prefix or not an ID; wraps ids.ErrInvalid
}

created, _ := ids.Time(id)                 // when the ID was made
```

## Format

```
emp _ 01JF8Z3K6V 0M2T7QW9XB4N5C8D
│   │   │          └─ 80 random bits (crypto/rand)
│   │   └─ 48-bit Unix time in milliseconds
│   └─ separator: "_" (default) or "-"
└─ optional prefix: 1–16 lowercase letters and digits, starting with a letter
```

The 128 bits are written as 26 [Crockford base32](https://www.crockford.com/base32.html) characters.

- **Sortable.** Fixed width and an ASCII-ordered alphabet, so sorting the strings sorts by creation time.
  IDs from one process are strictly increasing, even within one millisecond or if the clock steps back.
- **URL-safe and readable.** No `+`, `/` or `=`. With the default `_`, double-click selects the whole ID.
  Parsing ignores case and reads `I`/`L` as `1` and `O` as `0`.
- **Either separator parses.** `Parse` and `Check` accept `_` and `-`, and `String` keeps the one the ID was
  made with. Pick one per prefix: `-` sorts before `_`, so mixing them breaks time order.
- **Unique without coordination.** 80 random bits per millisecond per process.

## Using `ids.ID` as a field

`ids.New` returns a `string`, which suits domain types, JSON and protobuf. If you want an ID to be
validated when it is decoded, use `ids.ID` as the field type: it implements `encoding.TextMarshaler`
(so JSON works) and `sql.Scanner` / `driver.Valuer` (stored as text, zero value as `NULL`).

## Tests and compact storage

`ids.NewGenerator(ids.WithClock(fixed), ids.WithEntropy(r))` makes predictable IDs for tests. `ID.MarshalBinary`
stores an ID in 16 bytes plus its prefix; `ID.Bytes` and `ids.FromBytes` convert to and from the raw 128-bit value.

## License

MIT

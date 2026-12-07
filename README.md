# ttuuid

Timestamped and typed UUIDs, shared by elo and company. A ttuuid is a
[ULID](https://github.com/ulid/spec) stored as a `uuid.UUID` and written as a
lowercase ULID string. Its random part also carries a 16-bit type ID, so the
entity type of an ID can be read without a database lookup.

```go
id := ttuuid.MustNew(time.Now(), 65006)
ttuuid.String(id)  // "01jeg8k3m0..."
ttuuid.TypeId(id)  // 65006
ttuuid.Time(id)    // creation time, to the millisecond
```

## Layout

The last 16 characters of the ULID string are its random part. Bit i of the
type ID, most significant first, is the 4 bit (`0b00100`, the middle bit) of
the i-th of those characters. Every stored ID depends on this layout, so it
never changes. `ttuuid_test.go` pins it with hand-written vectors; code in
other languages that decodes the type should pass the same vectors.

## Type ID ranges

Each app numbers its entity types inside its own range, so an ID tells which
app and entity it belongs to. Never reuse or change a type ID: stored IDs carry
it.

| Range        | App     |
| ------------ | ------- |
| 1–65000      | company |
| 65001–65535  | elo     |

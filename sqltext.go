package orm

// constSQL is the type of every parameter that takes SQL text. Other packages
// cannot name it, so they can only pass a constant, or Unsafe.
type constSQL string

// Unsafe lets text that is not a constant be used as SQL: a query read from a
// file, made by a query builder or put together in a loop. Everywhere SQL text
// is taken, a constant works without it and anything else does not compile,
// so every place where an injection could be is found by searching for
// orm.Unsafe. Text that came from a request must never be in it; pass that as
// a value, or use Filter and Sort.
func Unsafe(query string) constSQL { return constSQL(query) }

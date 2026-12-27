# What is in the database

[goichi-orm](../README.md)

- [Tables and views](#tables-and-views)
- [Columns and indexes](#columns-and-indexes)
- [The CREATE statement](#the-create-statement)
- [One value in every table](#one-value-in-every-table)

These functions take the place of `SHOW TABLES`, `SHOW COLUMNS` and queries on
`information_schema`. They are the same on every database and work on a
[DB that only reads](running.md#a-db-that-only-reads). To compare the tables with your structs use
[`Check`](migrations.md).

## Tables and views

```go
tables, err := db.Tables(ctx)       // tables alone
views, err := db.Views(ctx)         // views alone, materialized ones too
all, err := db.TablesAndViews(ctx)  // both; Kind and IsView tell them apart

for _, t := range tables {
	fmt.Println(t.Schema, t.Name, t.Kind, t.Comment)
}
```

- They look where a name without a schema is looked up: the `search_path` on Postgres, the database of the
  connection on MySQL and MariaDB, `main` on SQLite. Name others to read those instead:
  `db.Tables(ctx, "reports", "archive")`.
- Tables the database keeps for itself are left out. What the user of the connection has no right to see, MySQL and MariaDB
  leave out too.
- A partition on Postgres is in the list, with the table it is part of in `PartitionOf`.

## Columns and indexes

```go
cols, err := db.Columns(ctx, "patients")
for _, c := range cols {
	fmt.Println(c.Name, c.Type, c.Nullable, c.PrimaryKey > 0)
}

indexes, err := db.Indexes(ctx, "reports.visits")
```

- The name may come from a variable: it is sent as a value.
- A table that is not there is `orm.ErrNoTable`, not an empty list.
- `Type`, `Default` and `Method` are written as the database writes them, so they differ from one database to the next.

## The CREATE statement

`db.CreateSQL(ctx, "patients")` is `SHOW CREATE TABLE` on MySQL and MariaDB, and what SQLite has stored.
Postgres does not keep one for a table: there the error is `errors.ErrUnsupported`, and
`pg_dump --schema-only --table=patients` writes it. For a view it works everywhere.

## One value in every table

`FindColumns` returns each table that has a column of one of these names, in one query. `ChangeValue` writes a new
value over the old one there. Two numbers of one patient become one:

```go
if from == "" || to == "" || from == to {
	return errors.New("two different numbers are needed")
}
found, err := db.FindColumns(ctx, "hn")
if err != nil {
	return err
}
err = db.Tx(ctx, func(tx *orm.DB) error {
	for _, c := range found {
		if c.Table.Name == "patients" {
			continue // the patient itself needs its own rule
		}
		if _, err := tx.ChangeValue(ctx, c, from, to); err != nil {
			return err
		}
	}
	return nil
})
```

- In a `Tx` either every table is changed or none. When both values are in one unique key, the error is
  `orm.ErrDuplicate` with the table and the column, and your code decides which row stays.
- Each `ChangeValue` reads the whole table when no index starts with the column.
- On MySQL and MariaDB the collation of the column decides what is equal to the old value: with `utf8mb4_0900_ai_ci`
  `abc` is `ABC` and `ไก่` is `ไก้`. For numbers written as text it makes no difference.
- It is a plain `UPDATE`: `updated_at`, a `version` field and the user of `WithUser` are not written.
- Views, generated columns and partitions are not in the result, as they follow the tables they come from.
- On D1 use [`Batch`](sqlite.md) in place of `Tx`; the number of rows is not known there.
- The list is of one database. Tables in another one need a `DB` and a `Tx` of their own.

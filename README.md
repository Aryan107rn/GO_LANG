# Go Language Learning

A beginner-first, runnable Go notebook. Topics stop at **arrays, slices, and maps**.
Structs, methods, interfaces, pointers, concurrency, and other later topics are intentionally omitted.

## Run a lesson

Each numbered directory is an independent `package main` program:

```sh
go run ./01-basics
go run ./09-maps
go test ./...
```

## Learning path

1. `01-basics` — program/package/import/main, printing, comments
2. `02-variables` — declarations, types, zero values, constants, scope
3. `03-operators` — arithmetic, comparison, logical, assignment
4. `04-conditionals` — `if`, `else if`, `else`, `switch`
5. `05-loops` — `for`, `range`, `break`, `continue`
6. `06-functions` — parameters, return values, named returns, variadic functions
7. `07-arrays` — fixed length, initialization, indexing, iteration, value copying
8. `08-slices` — literals, indexing, slicing, `len`, `cap`, `append`, `make`, `copy`
9. `09-maps` — create, read, update, delete, existence check, iteration

Each folder has one descriptive `main.go`; comments explain the pattern being shown.

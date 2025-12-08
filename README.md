# SQL Split

Fast and Streaming split SQL for MySQL dialect from file or literal string.

> [!IMPORTANT]
> This package assumes that the input SQL is valid. Invalid SQL may lead to unexpected results.

## Usage

Require go1.23 or newer, because we use [iter](https://pkg.go.dev/iter).

```bash
go get -u github.com/Thearas/sqlsplit
```

```go
import (
    "fmt"
    "github.com/Thearas/sqlsplit"
)

func main() {
    sql := `CREATE TABLE users (id INT, name VARCHAR(100)); INSERT INTO users (id, name) VALUES (1, 'Alice')`

    // from string
    statements := sqlsplit.SplitString(sql)
    for stmt, err := range statements {
        if err != nil {
            panic("Error: ", err)
        }
        fmt.Println(stmt)
    }

    // from file, auto detect encoding
    statements, err := sqlsplit.SplitFile("path/to/sqlfile.sql")
    if err != nil {
        panic("Error: ", err)
    }
    for stmt, err := range statements {
        if err != nil {
            panic("Error: ", err)
        }
        fmt.Println(stmt)
    }
}
```

## Thanks

[Copilot](https://copilot.github.com).

# Architecture

Dependencies point inward:

```text
HTTP handler -> service -> domain
                    ^
                    |
              MySQL adapter
```

Keep transport and database details out of `domain`. Define persistence interfaces in the package that consumes them (`service`), then implement those interfaces in `repository/mysql`.

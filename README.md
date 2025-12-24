# SQL to Go Model Generator

A Go utility that analyzes an SQLite database and automatically generates Go struct models and CRUD queries (SELECT and INSERT) for all tables.

## Features

- **Automatic Model Generation**: Creates Go structs with proper field types based on SQLite table schemas.
- **Query Generation**: Generates SELECT and INSERT SQL queries for each table.
- **SQLite Support**: Specifically designed for SQLite databases.
- **Generated Code**: Outputs clean, idiomatic Go code in a `generated/` directory.

## Installation

1. Ensure you have Go installed (version 1.19 or later recommended).
2. Clone or download this repository.
3. Navigate to the project directory and run:

   ```bash
   go mod tidy
   ```

## Usage

Run the utility with the path to your SQLite database file as the argument:

```bash
go run main.go /path/to/your/database.db
```

This will generate:
- `generated/models.go`: Go struct definitions for each table.
- `generated/queries.go`: SQL query constants and helper functions.

### Example

Assuming you have an SQLite database `example.db` with tables like `users` and `posts`:

```bash
go run main.go example.db
```

The generated models might look like:

```go
type User struct {
    ID       int    `json:"id"`
    Name     string `json:"name"`
    Email    string `json:"email"`
    CreatedAt string `json:"created_at"`
}
```

And queries would include SELECT and INSERT statements for each table.

## How It Works

1. **Database Analysis**: Connects to the SQLite database and introspects table schemas using SQLite's PRAGMA statements.
2. **Type Mapping**: Maps SQLite column types to appropriate Go types (e.g., INTEGER → int, TEXT → string).
3. **Code Generation**: Uses Go templates to generate struct definitions and SQL queries.
4. **Output**: Writes generated code to the `generated/` directory (which is gitignored by default).

## Project Structure

- `main.go`: Entry point for the CLI tool.
- `internal/database.go`: Database connection and schema inspection logic.
- `internal/model_generator.go`: Logic for generating Go structs.
- `internal/queries_generator.go`: Logic for generating SQL queries.
- `internal/types.go`: Type mapping utilities.
- `generated/`: Directory containing generated code (ignored by Git).

## Requirements

- Go 1.19+
- SQLite database file

## Contributing

Feel free to submit issues or pull requests for improvements!

## License

This project is open-source. See LICENSE file for details (if applicable).
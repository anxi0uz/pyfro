// Command pyfro generates an opinionated FastAPI application with PostgreSQL,
// Redis, JWT authentication, Alembic migrations, structured logging, and
// container configuration.
package main

import "github.com/anxi0uz/pyfro/cmd"

func main() {
	cmd.Execute()
}

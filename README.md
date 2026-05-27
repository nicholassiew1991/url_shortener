# Url Shortener

Simple Url Shortener App.

Just for fun and learning.

## Environment Setup

### Prerequisites

Before begin, ensure following are installed:
* **Go**
* **NodeJS**
* **PostgreSQL**
* [**golang-migrate**](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) (Required for database migrations)

### Run Database Migration

```bash
migrate -path ./deployments/databases/migrations/url-shortener -database "postgres://[username]:[password]@[host]:[port]/[database_name]?sslmode=disable" up
```
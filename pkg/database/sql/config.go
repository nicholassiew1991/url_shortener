package sql

import "fmt"

type dbConnectionParam interface {
	driver() string
	host() string
	database() string
	fullServerName() string
	connectionString() string
}

type BaseDbConnectionParam struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
}

type PostgresDbConnectionParam struct {
	Base BaseDbConnectionParam
}

func (config *PostgresDbConnectionParam) driver() string {
	return "postgres"
}

func (config *PostgresDbConnectionParam) host() string {
	return fmt.Sprintf("%s:%d", config.Base.Host, config.Base.Port)
}

func (config *PostgresDbConnectionParam) database() string {
	return config.Base.Database
}

func (config *PostgresDbConnectionParam) fullServerName() string {
	return fmt.Sprintf("%s@%s", config.database(), config.host())
}

func (config *PostgresDbConnectionParam) connectionString() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		config.Base.Host, config.Base.Port, config.Base.User, config.Base.Password, config.database())
}

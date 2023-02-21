package config

import "os"

type Database interface{}

type PsqlDbConnection struct {
	DbHost     string
	DbPort     string
	DbName     string
	DbUsername string
	DbPassword string
}

type DatabaseConfig struct {
	Psql PsqlDbConnection
}

func DatabaseNew() Database {
	return &DatabaseConfig{
		Psql: PsqlDbConnection{
			DbHost:     os.Getenv("DB_HOST"),
			DbPort:     os.Getenv("DB_PORT"),
			DbName:     os.Getenv("DB_NAME"),
			DbUsername: os.Getenv("DB_USER"),
			DbPassword: os.Getenv("DB_PASS"),
		},
	}
}

//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
)

func InitializeMySQLService() *Service {
	panic(wire.Build(MySQLSet))
}

func InitializeMongoDBService() *Service {
	panic(wire.Build(MongoDBSet))
}

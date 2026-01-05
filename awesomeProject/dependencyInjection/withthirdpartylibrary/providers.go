package main

import "github.com/google/wire"

func NewMySQL() *MySQL {
	return &MySQL{name: "mysql - connection params"}
}

func NewMongoDB() *MongoDB {
	return &MongoDB{name: "mongo - connection params"}
}

func ProvideMySQLDatabase() Database {
	return NewMySQL()
}

func ProvideMongoDBDatabase() Database {
	return NewMongoDB()
}

var MySQLSet = wire.NewSet(
	ProvideMySQLDatabase,
	NewService,
)

var MongoDBSet = wire.NewSet(
	ProvideMongoDBDatabase,
	NewService,
)

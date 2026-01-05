package main

import "fmt"

type Database struct {
	name string
}

func (d *Database) Connect() {
	fmt.Println("Connected to", d.name)
}

type Service struct {
	db *Database
}

func (s *Service) PerformTask() {
	s.db.Connect()
	fmt.Println("Performing task...")
}

func main() {
	postgresDB := &Database{name: "postgres"}
	postgresService := &Service{db: postgresDB}
	postgresService.PerformTask()

	mysqlDB := &Database{name: "mysql"}
	mysqlService := &Service{db: mysqlDB}
	mysqlService.PerformTask()
}

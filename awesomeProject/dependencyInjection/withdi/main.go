package main

import "fmt"

type Database interface {
	Connect()
}

type MySQL struct {
	name string
}

func (m *MySQL) Connect() {
	fmt.Println("Connected to MySQL", m.name)
}

type MongoDB struct {
	name string
}

func (m *MongoDB) Connect() {
	fmt.Println("Connected to MongoDB", m.name)
}

type Service struct {
	db Database
}

func (s *Service) PerformTask() {
	s.db.Connect()
	fmt.Println("Performing task...")
}

func main() {
	mysqlDB := &MySQL{name: "mysql - connection params"}
	mysqlService := &Service{db: mysqlDB}
	mysqlService.PerformTask()

	mongoDB := &MongoDB{name: "mongo - connection params"}
	mongoService := &Service{db: mongoDB}
	mongoService.PerformTask()
}

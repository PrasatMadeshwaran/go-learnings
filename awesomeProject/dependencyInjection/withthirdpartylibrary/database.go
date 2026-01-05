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

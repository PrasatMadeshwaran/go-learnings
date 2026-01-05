package main

type Service struct {
	db Database
}

func NewService(db Database) *Service {
	return &Service{db: db}
}

func (s *Service) PerformTask() {
	s.db.Connect()
}

package entity

import "time"

type VechileCounterRecord struct {
	DirectionID int
	VechileType string
	Time        time.Time
}

type VechileCounterStore struct {
	store []VechileCounterRecord
}

func NewVechileCounterStore() *VechileCounterStore {
	return &VechileCounterStore{store: []VechileCounterRecord{}}
}

func (s *VechileCounterStore) Add(record VechileCounterRecord) {
	s.store = append(s.store, record)
}

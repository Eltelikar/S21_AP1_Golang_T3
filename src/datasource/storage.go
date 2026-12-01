package datasource

import "sync"

type Storage struct {
	sessions sync.Map
}

func NewStorage() *Storage {
	return &Storage{}
}

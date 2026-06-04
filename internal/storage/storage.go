package storage

import "sync"

type Entry struct {
	key      string
	data     []byte
	tombstone bool
}

type Memtable struct {
	data map[string]Entry
}

func NewMemtable() *Memtable {
	return &Memtable{data: make(map[string]Entry)}
}

func (m *Memtable) Put(key string, data []byte) {
	entry := Entry{key: key, data: data}
	m.data[key] = entry
}

func (m *Memtable) Delete(key string) {
	entry := Entry{key: key, tombstone: true}
	m.data[key] = entry
}

type Tablet struct{}

type Storage struct {
	mu       sync.Mutex
	memtable *Memtable
	tablets  []*Tablet
}

func New() *Storage {
	return &Storage{
		memtable: NewMemtable(),
	}
}

func (s *Storage) Put(key string, data []byte) error {
	return nil
}

func (s *Storage) Get(key string) ([]byte, error) {
	return nil, nil
}

package skiplist

type Entry struct {
	Key   int
	Value []byte
}

type Skiplist struct {
	Entries []Entry
}

func New() *Skiplist {
	return &Skiplist{}
}

func (s *Skiplist) Put(key int, value []byte) {

}

func (s *Skiplist) Get(key int) (value []byte, ok bool) {
	return nil, false
}

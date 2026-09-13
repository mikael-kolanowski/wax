package bloom

const capacity = 4096

type BloomFilter struct {
	bitmap []int
}

func New() *BloomFilter {
	return &BloomFilter{}
}

func (b *BloomFilter) Put(element int) {

}

func (b *BloomFilter) Contains(element int) bool {
	return false
}

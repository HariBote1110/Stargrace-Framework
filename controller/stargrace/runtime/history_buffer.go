package runtime

type HistoryBuffer struct {
	capacity int
	values   []float64
}

func NewHistoryBuffer(capacity int) *HistoryBuffer {
	if capacity <= 0 {
		capacity = 1
	}

	return &HistoryBuffer{
		capacity: capacity,
		values:   make([]float64, 0, capacity),
	}
}

func (b *HistoryBuffer) Push(value float64) {
	b.values = append(b.values, value)
	if len(b.values) > b.capacity {
		b.values = b.values[len(b.values)-b.capacity:]
	}
}

func (b *HistoryBuffer) Values() []float64 {
	return append([]float64(nil), b.values...)
}

func (b *HistoryBuffer) Len() int {
	return len(b.values)
}

func (b *HistoryBuffer) Last() (float64, bool) {
	if len(b.values) == 0 {
		return 0, false
	}

	return b.values[len(b.values)-1], true
}

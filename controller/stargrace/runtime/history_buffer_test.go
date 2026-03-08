package runtime

import "testing"

func TestHistoryBufferKeepsLatestValues(t *testing.T) {
	buffer := NewHistoryBuffer(3)
	buffer.Push(10)
	buffer.Push(20)
	buffer.Push(30)
	buffer.Push(40)

	values := buffer.Values()
	if len(values) != 3 {
		t.Fatalf("unexpected values length: %d", len(values))
	}
	if values[0] != 20 || values[1] != 30 || values[2] != 40 {
		t.Fatalf("unexpected values: %+v", values)
	}
}

func TestHistoryBufferValuesAreCopied(t *testing.T) {
	buffer := NewHistoryBuffer(2)
	buffer.Push(5)
	buffer.Push(9)

	values := buffer.Values()
	values[0] = 999

	latest := buffer.Values()
	if latest[0] != 5 {
		t.Fatalf("history values should be immutable from caller: %+v", latest)
	}
}

func TestHistoryBufferLast(t *testing.T) {
	buffer := NewHistoryBuffer(2)
	if _, ok := buffer.Last(); ok {
		t.Fatal("empty buffer should not return last value")
	}

	buffer.Push(7)
	last, ok := buffer.Last()
	if !ok || last != 7 {
		t.Fatalf("unexpected last value: ok=%v value=%v", ok, last)
	}
}

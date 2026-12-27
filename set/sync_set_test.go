package set

import (
	"testing"

	"github.com/ghosind/collection"
	"github.com/ghosind/go-assert"
)

var syncSetConstructor = func(initData ...[]int) collection.Set[int] {
	if len(initData) > 0 && len(initData[0]) > 0 {
		return NewSyncSetFrom(initData[0]...)
	}
	return NewSyncSet[int]()
}

func TestSyncSet(t *testing.T) {
	a := assert.New(t)

	testSet(a, syncSetConstructor)
}

func TestSyncSetAddAfterRemove(t *testing.T) {
	for _, makeDirty := range []bool{false, true} {
		name := "deleted entry in read map"
		if makeDirty {
			name = "deleted entry omitted from dirty map"
		}
		t.Run(name, func(t *testing.T) {
			s := NewSyncSetFrom(1)
			if !s.Remove(1) {
				t.Fatal("Remove(1) reported no change")
			}
			if makeDirty {
				s.Add(2)
			}
			if !s.Add(1) || !s.Contains(1) {
				t.Error("Add(1) did not restore the removed element")
			}
			if s.Add(1) {
				t.Error("Add(1) reported a change for an existing element")
			}
			if makeDirty && !s.ContainsAll(1, 2) {
				t.Errorf("set contains %v after restoring 1, want 1 and 2", s.ToSlice())
			}
		})
	}
}

func TestSyncSetAddAllContinuesPastExistingElements(t *testing.T) {
	s := NewSyncSetFrom(1, 2)
	if !s.Remove(2) {
		t.Fatal("Remove(2) reported no change")
	}

	// Adding 3 builds a dirty map. The batch must also restore 2 and add 4.
	if !s.AddAll(1, 3, 1, 2, 4, 4) {
		t.Error("AddAll reported no change")
	}
	if !s.ContainsAll(1, 2, 3, 4) || s.Size() != 4 {
		t.Errorf("AddAll left elements %v, want 1, 2, 3 and 4", s.ToSlice())
	}
	if s.AddAll(4, 1, 2, 3) {
		t.Error("AddAll reported a change for existing elements")
	}
	if s.AddAll() {
		t.Error("AddAll reported a change for an empty batch")
	}
}

func BenchmarkSyncSet_Add(b *testing.B) {
	benchmarkSet_Add(b, syncSetConstructor, true)
}

func BenchmarkSyncSet_Contains(b *testing.B) {
	benchmarkSet_Contains(b, syncSetConstructor, true)
}

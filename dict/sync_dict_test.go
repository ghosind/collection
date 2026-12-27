package dict

import (
	"testing"

	"github.com/ghosind/collection"
	"github.com/ghosind/go-assert"
)

func syncDictConstructor(initData ...map[string]string) collection.Dict[string, string] {
	if len(initData) == 0 || len(initData[0]) == 0 {
		return NewSyncDict[string, string]()
	}
	return NewSyncDictFrom(initData[0])
}

func TestSyncDict(t *testing.T) {
	a := assert.New(t)

	testDict(a, syncDictConstructor)
}

func TestSyncDictUpdatesAfterRemove(t *testing.T) {
	for _, makeDirty := range []bool{false, true} {
		name := "deleted entry in read map"
		if makeDirty {
			name = "deleted entry omitted from dirty map"
		}
		newDict := func(t *testing.T) *SyncDict[string, string] {
			t.Helper()
			d := NewSyncDictFrom(map[string]string{"key": "old"})
			if got := d.Remove("key"); got != "old" {
				t.Fatalf("Remove(key) = %q, want old", got)
			}
			if makeDirty {
				d.Put("other", "untouched")
			}
			return d
		}
		t.Run(name+"/Put", func(t *testing.T) {
			d := newDict(t)
			if got := d.Put("key", "new"); got != "" {
				t.Errorf("Put(key, new) = %q, want zero value", got)
			}
			wantSize := 1
			if makeDirty {
				wantSize = 2
			}
			if size := d.Size(); size != wantSize {
				t.Errorf("Size() = %d, want %d", size, wantSize)
			}
			if got, ok := d.Get("key"); !ok || got != "new" {
				t.Errorf("Get(key) = (%q, %t), want (new, true)", got, ok)
			}
		})
		t.Run(name+"/Replace", func(t *testing.T) {
			d := newDict(t)
			if got, ok := d.Replace("key", "new"); ok || got != "" {
				t.Errorf("Replace(key, new) = (%q, %t), want zero value and false", got, ok)
			}
			if d.ContainsKey("key") {
				t.Error("Replace inserted a removed key")
			}
		})
	}
}

func BenchmarkSyncDict_Get(b *testing.B) {
	benchmarkDict_Get(b, syncDictConstructor, true)
}

func BenchmarkSyncDict_Put(b *testing.B) {
	benchmarkDict_Put(b, syncDictConstructor, true)
}

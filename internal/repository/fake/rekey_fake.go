package fake

import (
	"bytes"
	"context"
	"sort"
	"sync"

	"github.com/denisakp/ogoune/internal/port"
)

// RekeyFake is an in-memory port.RekeyRepository (spec 097).
type RekeyFake struct {
	mu   sync.Mutex
	data map[port.RekeyTarget]map[string][]byte
	// BeforeSwap, when set, runs before each swap (tests use it to simulate a
	// concurrent writer or an interruption). A non-nil error aborts the swap.
	BeforeSwap func(target port.RekeyTarget, id string) error
	Swaps      int
}

func NewRekeyFake() *RekeyFake {
	return &RekeyFake{data: map[port.RekeyTarget]map[string][]byte{}}
}

func (f *RekeyFake) Put(target port.RekeyTarget, id string, v []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.data[target] == nil {
		f.data[target] = map[string][]byte{}
	}
	f.data[target][id] = append([]byte(nil), v...)
}

func (f *RekeyFake) Get(target port.RekeyTarget, id string) []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]byte(nil), f.data[target][id]...)
}

func (f *RekeyFake) ListEncrypted(_ context.Context, target port.RekeyTarget, afterID string, limit int) ([]port.RekeyValue, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := make([]string, 0, len(f.data[target]))
	for id := range f.data[target] {
		if id > afterID {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	if len(ids) > limit {
		ids = ids[:limit]
	}
	out := make([]port.RekeyValue, 0, len(ids))
	for _, id := range ids {
		out = append(out, port.RekeyValue{ID: id, Value: append([]byte(nil), f.data[target][id]...)})
	}
	return out, nil
}

func (f *RekeyFake) SwapEncrypted(_ context.Context, target port.RekeyTarget, id string, oldValue, newValue []byte) (bool, error) {
	if f.BeforeSwap != nil {
		if err := f.BeforeSwap(target, id); err != nil {
			return false, err
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if !bytes.Equal(f.data[target][id], oldValue) {
		return false, nil
	}
	f.data[target][id] = append([]byte(nil), newValue...)
	f.Swaps++
	return true, nil
}

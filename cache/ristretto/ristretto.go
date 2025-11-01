package ristretto

import (
	"rfx/cache"
	"rfx/models"
	"time"

	"github.com/dgraph-io/ristretto"
)

type Ristretto struct {
	Cache *ristretto.Cache
}

func NewRistrettoConnection() cache.Interface {
	cache, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: 1e7,     // number of keys to track frequency of (10M).
		MaxCost:     1 << 30, // maximum cost of cache (1GB).
		BufferItems: 64,      // number of keys per Get buffer.
	})
	if err != nil {
		panic(err)
	}
	ristretto := &Ristretto{
		Cache: cache,
	}
	return ristretto
}

func (r *Ristretto) SetTx(key string, tx *models.Transaction, d time.Duration) bool {
	ok := r.Cache.SetWithTTL(key, tx, 1, d)
	r.Cache.Wait()
	return ok
}

func (r *Ristretto) GetTx(key string) (interface{}, bool) {
	val, ok := r.Cache.Get(key)
	return val, ok
}

func (r *Ristretto) SetResetPin(key string, pin string, d time.Duration) bool {
	ok := r.Cache.SetWithTTL(key, pin, 1, d)
	r.Cache.Wait()
	return ok
}

func (r *Ristretto) GetPasswordResetPin(key string) (interface{}, bool) {
	val, ok := r.Cache.Get(key)
	return val, ok
}

func (r *Ristretto) DeletePasswordResetPin(key string) {
	r.Cache.Del(key)
}

// func (r *Ristretto) Delete(key string) {
// 	r.Cache.Del(key)
// }

// func (r *Ristretto) KeyExist(key string) bool {
// 	_, ok := r.Cache.Get(key)
// 	return ok
// }

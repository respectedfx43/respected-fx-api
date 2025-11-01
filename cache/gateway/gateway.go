package gateway

import (
	"rfx/cache"
	"rfx/cache/ristretto"
)

type CACHETYPE string

const (
	REDIS     CACHETYPE = "redis"
	MEMCACHE  CACHETYPE = "memcache"
	RISTRETTO CACHETYPE = "ristretto"
)

func ConnectCache(options CACHETYPE) cache.Interface {
	switch options {
	case REDIS:
		// return redis.NewRedisCacheConnection(connection)
	case MEMCACHE:
		// return memcache.NewMemCacheConnection(connection)
	case RISTRETTO:
		return ristretto.NewRistrettoConnection()
	}
	return nil
}

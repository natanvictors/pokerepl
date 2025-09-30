package internal

import "time"

type Cache struct {
	map[string]cacheEntry

}

type cacheEntry struct {
	createdAt time.Time
	val []byte
}
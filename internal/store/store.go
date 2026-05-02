package store

import (
	"hash/fnv"
	"sync"
)

type Obj struct {
	Value     string
	ExpiresAt int64
}

type Shard struct {
	Data sync.Map
}

type Store struct {
	shards     []*Shard
	shardCount int
}

func NewStore(shardCount int) *Store {

	shards := make([]*Shard, shardCount)

	for i := 0; i < shardCount; i++ {
		shards[i] = &Shard{}
	}

	return &Store{
		shards:     shards,
		shardCount: shardCount,
	}
}

func (s *Store) GetShard(key string) *Shard {
	hasher := fnv.New32a()
	hasher.Write([]byte(key))
	hashValue := hasher.Sum32()

	shardIndex := int(hashValue) % s.shardCount

	return s.shards[shardIndex]
}

package store

import (
	"hash/fnv"
	"sync"
	"time"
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

	Watchers sync.Map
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

func (s *Store) StartSweeper(interval time.Duration) {

	go func() {

		for {

			time.Sleep(interval)

			for _, shard := range s.shards {

				shard.Data.Range(func(key, value interface{}) bool {

					obj := value.(*Obj)

					if obj.ExpiresAt != -1 && time.Now().UnixMilli() >= obj.ExpiresAt {
						shard.Data.Delete(key)
					}

					return true
				})

			}

		}

	}()

}

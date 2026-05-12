package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/himanshu/cubedb/internal/parser"
	"github.com/himanshu/cubedb/internal/server"
	"github.com/himanshu/cubedb/internal/store"
)

func main() {
	db := store.NewStore(16)

	aof, err := store.NewAOF("database.aof")

	if err != nil {
		panic(err)
	}
	defer aof.Close()

	lines, _ := store.Readlines("database.aof")

	for _, line := range lines {

		parts := parser.ParseText(line)

		command := strings.ToUpper(parts[0])

		if command == "SET" && len(parts) >= 3 {

			key := parts[1]
			value := parts[2]

			expiresAt := int64(-1)

			if len(parts) >= 4 {
				seconds := parts[3]

				var sec int64
				fmt.Sscanf(seconds, "%d", &sec)
				expiresAt = time.Now().UnixMilli() + (sec * 1000)
			}

			obj := &store.Obj{
				Value:     value,
				ExpiresAt: expiresAt,
			}

			shard := db.GetShard(key)
			shard.Data.Store(key, obj)

		}

	}

	fmt.Printf("Recovered %d commands from disk!\n", len(lines))

	db.StartSweeper(10 * time.Second)
	server.Start(db, aof)
}

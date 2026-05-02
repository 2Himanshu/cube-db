package main

import (
	"github.com/himanshu/cubedb/internal/server"
	"github.com/himanshu/cubedb/internal/store"
)

func main() {
	db := store.NewStore(16)

	server.Start(db)
}

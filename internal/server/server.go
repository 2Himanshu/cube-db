package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/himanshu/cubedb/internal/store"
)

func Start(db *store.Store) {
	listener, err := net.Listen("tcp", ":7379")

	if err != nil {
		panic(err)
	}

	fmt.Println("cube db started on port 7379!")

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go handleClient(conn, db)
	}

}

func handleClient(conn net.Conn, db *store.Store) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)

	for scanner.Scan() {
		text := scanner.Text()
		parts := strings.Split(text, " ")

		if len(parts) == 0 {
			continue
		}

		command := strings.ToUpper(parts[0])

		switch command {
		case "SET":
			if len(parts) >= 3 {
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
				fmt.Fprint(conn, "+OK\r\n")
			}
		case "GET":
			if len(parts) >= 2 {
				key := parts[1]
				shard := db.GetShard(key)
				val, ok := shard.Data.Load(key)
				if ok {
					obj := val.(*store.Obj)

					if obj.ExpiresAt != -1 && time.Now().UnixMilli() >= obj.ExpiresAt {
						shard.Data.Delete(key)
						fmt.Fprintf(conn, "+(nil) (expired)\r\n")
						continue
					}

					fmt.Fprintf(conn, "+%s\r\n", obj.Value)
				} else {
					fmt.Fprint(conn, "+(nil)\r\n")
				}

			}
		default:
			fmt.Fprint(conn, "-ERR unknown command\r\n")
		}

	}
}

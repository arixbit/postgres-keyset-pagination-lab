package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/arixbit/postgres-keyset-pagination-lab/internal/db"
	"github.com/arixbit/postgres-keyset-pagination-lab/internal/lab"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := lab.Reset(ctx, pool, lab.DefaultRows); err != nil {
		log.Fatal(err)
	}
	count, err := lab.CountPosts(ctx, pool)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("ready posts=%d\n", count)
}

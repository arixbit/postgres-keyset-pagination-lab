package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/arixbit/postgres-keyset-pagination-lab/internal/db"
	"github.com/arixbit/postgres-keyset-pagination-lab/internal/lab"
	"github.com/arixbit/postgres-keyset-pagination-lab/internal/pagination"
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

	page, err := pagination.ListOffset(ctx, pool, 20, 20000)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("mode=offset limit=20 offset=20000 rows=%d elapsed=%s\n", len(page.Items), page.Elapsed)
	if len(page.Items) > 0 {
		fmt.Printf("first_id=%d last_id=%d\n", page.Items[0].ID, page.Items[len(page.Items)-1].ID)
	}
}

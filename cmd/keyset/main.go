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

	if err := lab.Reset(ctx, pool, 100); err != nil {
		log.Fatal(err)
	}

	first, err := pagination.ListKeyset(ctx, pool, 10, nil)
	if err != nil {
		log.Fatal(err)
	}
	second, err := pagination.ListKeyset(ctx, pool, 10, first.NextCursor)
	if err != nil {
		log.Fatal(err)
	}

	encoded, err := pagination.EncodeCursor(*first.NextCursor)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("first_page rows=%d first_id=%d last_id=%d elapsed=%s\n", len(first.Items), first.Items[0].ID, first.Items[len(first.Items)-1].ID, first.Elapsed)
	fmt.Printf("next_cursor=%s\n", encoded)
	fmt.Printf("second_page rows=%d first_id=%d last_id=%d elapsed=%s\n", len(second.Items), second.Items[0].ID, second.Items[len(second.Items)-1].ID, second.Elapsed)
}

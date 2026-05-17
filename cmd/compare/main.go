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
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := db.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	if err := lab.Reset(ctx, pool, lab.DefaultRows); err != nil {
		log.Fatal(err)
	}

	const depth = 20000

	offsetPage, err := pagination.ListOffset(ctx, pool, 20, depth)
	if err != nil {
		log.Fatal(err)
	}

	cursor, err := pagination.CursorAtOffset(ctx, pool, depth-1)
	if err != nil {
		log.Fatal(err)
	}
	keysetPage, err := pagination.ListKeyset(ctx, pool, 20, &cursor)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("offset rows=%d elapsed=%s first_id=%d last_id=%d\n", len(offsetPage.Items), offsetPage.Elapsed, offsetPage.Items[0].ID, offsetPage.Items[len(offsetPage.Items)-1].ID)
	fmt.Printf("keyset rows=%d elapsed=%s first_id=%d last_id=%d\n", len(keysetPage.Items), keysetPage.Elapsed, keysetPage.Items[0].ID, keysetPage.Items[len(keysetPage.Items)-1].ID)
}

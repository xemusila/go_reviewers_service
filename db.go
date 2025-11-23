package main

import (
    "context"
    "log"
    "os"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

func NewDB(ctx context.Context) *pgxpool.Pool {
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        dsn = "postgres://app:app@localhost:5433/pr_assign?sslmode=disable"
    }

    pool, err := pgxpool.New(ctx, dsn)
    if err != nil {
        log.Fatalf("create db pool: %v", err)
    }

    const maxAttempts = 10

    for i := 1; i <= maxAttempts; i++ {
        err = pool.Ping(ctx)
        if err == nil {
            log.Println("connected to db")
            return pool
        }

        log.Printf("db not ready yet (attempt %d/%d): %v", i, maxAttempts, err)
        time.Sleep(time.Second)
    }

    log.Fatalf("could not connect to db after %d attempts: %v", maxAttempts, err)
    return nil
}

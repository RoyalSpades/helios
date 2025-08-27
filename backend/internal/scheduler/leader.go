package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Try to become leader using a Postgres advisory lock.
func Run(ctx context.Context, pool *pgxpool.Pool) {
	lockKey := int64(42)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tryLead(ctx, pool, lockKey)
		}
	}
}

func tryLead(ctx context.Context, pool *pgxpool.Pool, key int64) {
	// acquire lock for this tick
	var got bool
	err := pool.QueryRow(ctx, "SELECT pg_try_advisory_lock($1)", key).Scan(&got)
	if err != nil {
		log.Printf("leader: lock err: %v", err); return
	}
	if !got { return }
	defer func() {
		_, _ = pool.Exec(ctx, "SELECT pg_advisory_unlock($1)", key)
	}()

	// You're the leader this tick: perform scheduler duties.
	log.Printf("leader: active tick")
	// TODO: expand cron, requeue retries, reap zombies
	time.Sleep(500 * time.Millisecond)
	_ = pgx.ErrNoRows // placeholder usage to keep imports
}

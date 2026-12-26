package seed

import (
	"context"
	"time"

	"github.com/AlanKha/GeekHack-Reimagined/backend/internal/database"
)

// SmallBench is the benchmark generator at a size that suits a unit test.
func SmallBench(ctx context.Context, db *database.DB) error {
	return load(ctx, db, benchData(benchSize{users: 200, threads: 400, posts: 5000, largestThread: 1000}, time.Now()))
}

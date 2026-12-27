// Package queue decides which recipient a worker handles next.
//
// PostgreSQL always holds the truth: a queue only carries ids. Losing the content of a queue
// delays emails, it never loses them. See docs/adr/0003-queue.md.
package queue

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// Queue is implemented on PostgreSQL (default) and on Redis (when POSTIER_REDIS_URL is set).
// Both implementations must pass the same tests.
type Queue interface {
	// Enqueue makes a recipient available from the given date. Doing it twice has no effect.
	Enqueue(ctx context.Context, recipientID uuid.UUID, at time.Time) error

	// Claim returns at most limit due recipients and hides them from other workers during the lease.
	// A recipient neither acknowledged nor enqueued again before the end of the lease comes back.
	Claim(ctx context.Context, limit int, lease time.Duration) ([]uuid.UUID, error)

	// Ack removes a recipient whose status is final.
	Ack(ctx context.Context, recipientID uuid.UUID) error
}

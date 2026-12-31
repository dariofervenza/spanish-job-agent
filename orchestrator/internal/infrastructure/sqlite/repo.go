package sqlite

import (
	"context"
	"errors"
	"time"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/ent"

	"github.com/dariofervenza/spanish-job-agent/orchestrator/internal/domain"
)

// timeNowUTC stamps a repository timestamp (BD 18: the repositories stamp —
// the domain stays clock-free; #6 stores timestamps in UTC).
func timeNowUTC() time.Time { return time.Now().UTC() }

// errUnitOfWorkNotBegun is returned by every operation of a unit-enlisted
// repository before Begin: the unit owns the transaction boundary, so there
// is no silent per-write autocommit outside a begun unit.
var errUnitOfWorkNotBegun = errors.New("unit of work not begun")

// repoBase is the client + enlistment state every repository shares:
// client is the Ent client the repository reads and writes through (the
// store's standalone client, or the unit's tx-bound client), and inUoW marks
// a unit-enlisted repository — the unit owns commit/rollback, so its
// repositories run inside the unit's transaction. A standalone repository
// (inUoW false) wraps each write in its own BEGIN IMMEDIATE transaction.
type repoBase struct {
	client *ent.Client
	inUoW  bool
}

// guard refuses any operation before the unit has begun (a nil client is
// only possible for unit-enlisted repositories constructed before Begin).
func (b *repoBase) guard() error {
	if b.client == nil {
		return errUnitOfWorkNotBegun
	}
	return nil
}

// withWrite runs fn through a transaction: the unit's own transaction when
// enlisted, or a fresh BEGIN IMMEDIATE transaction otherwise (committed on
// success, rolled back on error — a failed standalone write leaves nothing
// behind). fn returns RAW ent errors; the caller maps them through
// mapWriteError.
func (b *repoBase) withWrite(ctx context.Context, fn func(client *ent.Client) error) error {
	if err := b.guard(); err != nil {
		return err
	}
	if b.inUoW {
		return fn(b.client)
	}
	tx, err := b.client.Tx(ctx)
	if err != nil {
		return &domain.UnexpectedError{}
	}
	if err := fn(tx.Client()); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return &domain.UnexpectedError{}
	}
	return nil
}

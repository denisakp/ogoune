package service

import (
	"context"
	"fmt"

	"github.com/denisakp/ogoune/internal/port"
	"github.com/denisakp/ogoune/pkg/crypto"
)

// RekeyMode selects what Run does.
type RekeyMode int

const (
	// RekeyMigrate re-encrypts every value not under the current key.
	RekeyMigrate RekeyMode = iota
	// RekeyDryRun counts what would be converted and writes nothing.
	RekeyDryRun
	// RekeyVerify writes nothing and reports values not under the current key.
	RekeyVerify
)

// RekeyFailure identifies a value that could not be handled. It never carries
// the value or the key.
type RekeyFailure struct {
	Target port.RekeyTarget
	ID     string
	Reason string
}

// RekeyReport is the outcome of one run (spec 097, data-model).
type RekeyReport struct {
	CurrentKeyID string
	Converted    int // migrated (or, in dry-run, that would be)
	AlreadyOK    int // already under the current key
	Empty        int // empty/NULL, nothing to protect
	Conflicts    int // changed concurrently; picked up by the next run
	Leftover     int // verify: values not under the current key
	Failed       []RekeyFailure
}

// ExitCode maps a report to the command's exit status: 0 clean, 1 when work
// failed or remains (failed/unreadable values, concurrent changes to re-run,
// or, in verify mode, values not under the current key).
func (r RekeyReport) ExitCode() int {
	if len(r.Failed) > 0 || r.Conflicts > 0 || r.Leftover > 0 {
		return 1
	}
	return 0
}

// RekeyService moves every encrypted value under the keyring's current key
// (spec 097, FR-011..FR-013, FR-020). It is explicit-only: nothing calls it at
// start-up. Safe while Ogoune serves: readers accept both forms, and each
// update is a compare-and-swap so a concurrent edit is never overwritten.
type RekeyService struct {
	repo      port.RekeyRepository
	batchSize int
}

func NewRekeyService(repo port.RekeyRepository) *RekeyService {
	return &RekeyService{repo: repo, batchSize: 100}
}

func (s *RekeyService) Run(ctx context.Context, mode RekeyMode) (RekeyReport, error) {
	var rep RekeyReport
	currentID, _, err := crypto.GlobalKeyring().Current()
	if err != nil {
		return rep, fmt.Errorf("rekey: current key unavailable: %w", err)
	}
	rep.CurrentKeyID = currentID

	for _, target := range port.RekeyTargets() {
		after := ""
		for {
			page, err := s.repo.ListEncrypted(ctx, target, after, s.batchSize)
			if err != nil {
				return rep, err
			}
			for _, row := range page {
				if err := ctx.Err(); err != nil {
					return rep, err
				}
				if err := s.handle(ctx, mode, currentID, target, row, &rep); err != nil {
					return rep, err
				}
			}
			if len(page) < s.batchSize {
				break
			}
			after = page[len(page)-1].ID
		}
	}
	return rep, nil
}

func (s *RekeyService) handle(ctx context.Context, mode RekeyMode, currentID string, target port.RekeyTarget, row port.RekeyValue, rep *RekeyReport) error {
	if len(row.Value) == 0 {
		rep.Empty++
		return nil
	}
	raw := string(row.Value)
	keyID, err := crypto.KeyIDOf(raw)
	if err != nil {
		rep.Failed = append(rep.Failed, RekeyFailure{target, row.ID, "unreadable value"})
		return nil
	}
	if keyID == currentID {
		// Versioned under the current key: still prove it decrypts in verify mode.
		if mode == RekeyVerify {
			if _, err := crypto.Decrypt(raw); err != nil {
				rep.Failed = append(rep.Failed, RekeyFailure{target, row.ID, "cannot decrypt"})
				return nil
			}
		}
		rep.AlreadyOK++
		return nil
	}
	plain, err := crypto.Decrypt(raw)
	if err != nil {
		rep.Failed = append(rep.Failed, RekeyFailure{target, row.ID, "cannot decrypt with any known key"})
		return nil
	}
	switch mode {
	case RekeyVerify:
		rep.Leftover++
		return nil
	case RekeyDryRun:
		rep.Converted++
		return nil
	}
	fresh, err := crypto.Encrypt(plain)
	if err != nil {
		return fmt.Errorf("rekey: encrypt under the current key: %w", err)
	}
	swapped, err := s.repo.SwapEncrypted(ctx, target, row.ID, row.Value, []byte(fresh))
	if err != nil {
		return err
	}
	if !swapped {
		rep.Conflicts++
		return nil
	}
	rep.Converted++
	return nil
}

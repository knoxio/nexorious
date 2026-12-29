package usergame

import (
	"context"
	"fmt"
	"time"

	"github.com/uptrace/bun"

	"github.com/drzero42/nexorious/internal/db/models"
	"github.com/drzero42/nexorious/internal/enum"
	"github.com/drzero42/nexorious/internal/pool"
)

// StatusFields contains independent user decisions. Nil fields are unchanged;
// a Clear flag explicitly removes the corresponding nullable value.
type StatusFields struct {
	CompletionType   *enum.CompletionType
	CompletionStatus *enum.CompletionStatus
	CompletedAt      *time.Time
	ClearCompletedAt bool
	Mastery          *enum.Mastery
	ClearMastery     bool
	Retired          *bool
	RetiredAt        *time.Time
	ClearRetiredAt   bool
}

// Validate rejects unsupported enum values and conflicting nullable field operations.
func (s StatusFields) Validate() error {
	if s.CompletionType != nil && !s.CompletionType.Valid() {
		return fmt.Errorf("invalid completion_type: %w", ErrValidation)
	}
	if s.CompletionStatus != nil && !s.CompletionStatus.Valid() {
		return fmt.Errorf("invalid completion_status: %w", ErrValidation)
	}
	if s.Mastery != nil && !s.Mastery.Valid() {
		return fmt.Errorf("invalid mastery: %w", ErrValidation)
	}
	if (s.ClearCompletedAt && s.CompletedAt != nil) || (s.ClearMastery && s.Mastery != nil) || (s.ClearRetiredAt && s.RetiredAt != nil) {
		return fmt.Errorf("conflicting status fields: %w", ErrValidation)
	}
	return nil
}

func (s StatusFields) empty() bool {
	return s.CompletionType == nil && s.CompletionStatus == nil && s.CompletedAt == nil && !s.ClearCompletedAt &&
		s.Mastery == nil && !s.ClearMastery && s.Retired == nil && s.RetiredAt == nil && !s.ClearRetiredAt
}

func applyIndependentStatus(ctx context.Context, tx bun.IDB, ugID, userID string, legacy *enum.PlayStatus, fields StatusFields, initial bool, legacyOriginal *enum.PlayStatus) error {
	if legacy == nil && fields.empty() && legacyOriginal == nil {
		return nil
	}
	var current models.UserGame
	err := tx.NewSelect().Model(&current).Where("id = ? AND user_id = ?", ugID, userID).For("UPDATE").Scan(ctx)
	if err != nil {
		return fmt.Errorf("load independent status: %w", err)
	}
	wasRetired := current.Retired
	if legacy != nil && (!initial || fields.CompletionStatus == nil) {
		switch *legacy {
		case enum.PlayStatusCompleted, enum.PlayStatusMastered, enum.PlayStatusDominated:
			current.CompletionStatus = enum.CompletionStatusCompleted
			if (*legacy == enum.PlayStatusMastered || *legacy == enum.PlayStatusDominated) && current.Mastery == nil {
				expert := enum.MasteryExpert
				current.Mastery = &expert
			}
		case enum.PlayStatusDropped, enum.PlayStatusNotInterested:
			current.Retired = true
		}
	}
	if fields.CompletionType != nil {
		current.CompletionType = *fields.CompletionType
	}
	if fields.CompletionStatus != nil {
		current.CompletionStatus = *fields.CompletionStatus
	}
	if fields.CompletedAt != nil {
		if current.CompletionStatus != enum.CompletionStatusCompleted {
			return fmt.Errorf("completed_at requires completed status: %w", ErrValidation)
		}
		current.CompletedAt = fields.CompletedAt
	} else if fields.ClearCompletedAt || current.CompletionStatus != enum.CompletionStatusCompleted {
		current.CompletedAt = nil
	}
	if fields.Mastery != nil {
		current.Mastery = fields.Mastery
	} else if fields.ClearMastery {
		current.Mastery = nil
	}
	if fields.Retired != nil {
		current.Retired = *fields.Retired
	}
	if fields.RetiredAt != nil {
		if !current.Retired {
			return fmt.Errorf("retired_at requires retirement: %w", ErrValidation)
		}
		current.RetiredAt = fields.RetiredAt
	} else if fields.ClearRetiredAt || !current.Retired {
		current.RetiredAt = nil
	} else if !wasRetired && !initial {
		now := time.Now().UTC()
		current.RetiredAt = &now
	}
	if initial {
		current.LegacyPlayStatus = legacyOriginal
		if current.LegacyPlayStatus == nil && fields.CompletionStatus == nil {
			current.LegacyPlayStatus = legacy
		}
	}

	_, err = tx.NewUpdate().Model(&current).
		Column("completion_type", "completion_status", "completed_at", "mastery", "retired", "retired_at", "legacy_play_status").
		WherePK().Exec(ctx)
	if err != nil {
		return fmt.Errorf("write independent status: %w", err)
	}
	if !wasRetired && current.Retired {
		return pool.LeaveAllPools(ctx, tx, ugID)
	}
	return nil
}

package usergame

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/uptrace/bun"

	"github.com/drzero42/nexorious/internal/enum"
)

// UpdateFieldsParams holds the parameters for UpdateFields.
// Non-nil pointer fields are written; nil means "leave unchanged".
// ClearPersonalRating explicitly sets personal_rating to NULL (distinct from
// PersonalRating==nil which means "leave unchanged").
// ClearPersonalNotes explicitly sets personal_notes to NULL (distinct from
// PersonalNotes==nil which means "leave unchanged"). A written note is stored
// cleaned by internal/notehtml.
type UpdateFieldsParams struct {
	UserID              string
	UserGameID          string
	PlayStatus          *enum.PlayStatus
	Status              StatusFields
	PersonalNotes       *string
	ClearPersonalNotes  bool
	PersonalRating      *int32
	ClearPersonalRating bool
	IsLoved             *bool
}

// UpdateFields applies a partial update to a user_games row. Only non-nil
// fields are written. Explicit retirement removes the game from planning pools
// in the same transaction. Returns ErrNotFound if the row does
// not belong to the user, ErrValidation if play_status is invalid.
func UpdateFields(ctx context.Context, db *bun.DB, p UpdateFieldsParams) error {
	if p.PlayStatus != nil && !p.PlayStatus.Valid() {
		return fmt.Errorf("invalid play_status %q: %w", *p.PlayStatus, ErrValidation)
	}

	if err := p.Status.Validate(); err != nil {
		return err
	}
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		err := lockStatusRow(ctx, tx, p.UserGameID, p.UserID)
		if err != nil {
			return err
		}

		if err := applyIndependentStatus(ctx, tx, p.UserGameID, p.UserID, p.PlayStatus, p.Status, false, nil); err != nil {
			return err
		}
		setClauses := []string{"updated_at = NOW()"}
		args := []any{}

		if p.PlayStatus != nil {
			setClauses = append(setClauses, "play_status = ?")
			args = append(args, *p.PlayStatus)
		}
		switch {
		case p.ClearPersonalNotes:
			setClauses = append(setClauses, "personal_notes = ?")
			args = append(args, nil)
		case p.PersonalNotes != nil:
			setClauses = append(setClauses, "personal_notes = ?")
			args = append(args, *cleanNote(p.PersonalNotes))
		}
		switch {
		case p.ClearPersonalRating:
			setClauses = append(setClauses, "personal_rating = ?")
			args = append(args, nil)
		case p.PersonalRating != nil:
			setClauses = append(setClauses, "personal_rating = ?")
			args = append(args, *p.PersonalRating)
		}
		if p.IsLoved != nil {
			setClauses = append(setClauses, "is_loved = ?")
			args = append(args, *p.IsLoved)
		}

		if len(args) == 0 && p.Status.empty() {
			// only updated_at — still a valid no-op, but return early
			return nil
		}

		args = append(args, p.UserGameID, p.UserID)
		query := fmt.Sprintf(
			`UPDATE user_games SET %s WHERE id = ? AND user_id = ?`,
			strings.Join(setClauses, ", "),
		)

		res, err := tx.NewRaw(query, args...).Exec(ctx)
		if err != nil {
			return fmt.Errorf("update user_game: %w", err)
		}
		rows, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("rows affected: %w", err)
		}
		if rows == 0 {
			return ErrNotFound
		}

		return nil
	})
}

// ProgressParams holds the parameters for RecordProgress.
type ProgressParams struct {
	UserID     string
	UserGameID string
	PlayStatus enum.PlayStatus
}

// RecordProgress verifies ownership and sets play_status on the user_games
// row, translating explicit legacy decisions into independent fields. It never
// promotes: the status the user sets is the status stored, even Not Started on
// a game with playtime (#2051).
// RowsAffected==0 → ErrNotFound. Returns ErrValidation for an invalid status.
func RecordProgress(ctx context.Context, db *bun.DB, p ProgressParams) error {
	if !p.PlayStatus.Valid() {
		return fmt.Errorf("invalid play_status %q: %w", p.PlayStatus, ErrValidation)
	}

	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		err := lockStatusRow(ctx, tx, p.UserGameID, p.UserID)
		if err != nil {
			return err
		}

		if err := applyIndependentStatus(ctx, tx, p.UserGameID, p.UserID, &p.PlayStatus, StatusFields{}, false, nil); err != nil {
			return err
		}
		res, err := tx.NewRaw(
			`UPDATE user_games SET play_status = ?, updated_at = NOW() WHERE id = ? AND user_id = ?`,
			p.PlayStatus, p.UserGameID, p.UserID,
		).Exec(ctx)
		if err != nil {
			return fmt.Errorf("update play_status: %w", err)
		}
		rows, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("rows affected: %w", err)
		}
		if rows == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// BulkStatusParams holds the parameters for SetPlayStatusBulk.
type BulkStatusParams struct {
	UserID      string
	UserGameIDs []string
	PlayStatus  enum.PlayStatus
	Status      StatusFields
}

// SetPlayStatusBulk updates play_status on each supplied user_game row (owned
// by UserID), applying explicit independent decisions, all in
// one transaction. Ids that are not the user's are skipped. Returns the count
// of rows actually updated.
func SetPlayStatusBulk(ctx context.Context, db *bun.DB, p BulkStatusParams) (int, error) {
	if p.PlayStatus != "" && !p.PlayStatus.Valid() {
		return 0, fmt.Errorf("invalid play_status %q: %w", p.PlayStatus, ErrValidation)
	}

	if err := p.Status.Validate(); err != nil {
		return 0, err
	}
	var legacy *enum.PlayStatus
	if p.PlayStatus != "" {
		legacy = &p.PlayStatus
	} else if p.Status.empty() {
		return 0, ErrValidation
	}
	var updated int
	err := db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, ugID := range p.UserGameIDs {
			err := lockStatusRow(ctx, tx, ugID, p.UserID)
			if errors.Is(err, ErrNotFound) {
				continue
			}
			if err != nil {
				return fmt.Errorf("lock user_game %s: %w", ugID, err)
			}
			if err := applyIndependentStatus(ctx, tx, ugID, p.UserID, legacy, p.Status, false, nil); err != nil {
				return err
			}
			if _, err := tx.NewRaw(
				`UPDATE user_games SET play_status = COALESCE(?, play_status), updated_at = NOW() WHERE id = ? AND user_id = ?`,
				legacy, ugID, p.UserID,
			).Exec(ctx); err != nil {
				return fmt.Errorf("bulk update user_game %s: %w", ugID, err)
			}
			updated++
		}
		return nil
	})
	return updated, err
}

// lockStatusRow locks the user's game, returning ErrNotFound if the user
// does not own the row.
func lockStatusRow(ctx context.Context, tx bun.IDB, ugID, userID string) error {
	var id string
	err := tx.NewRaw(
		`SELECT id FROM user_games WHERE id = ? AND user_id = ? FOR UPDATE`, ugID, userID,
	).Scan(ctx, &id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("lock user game status: %w", err)
	}
	return nil
}

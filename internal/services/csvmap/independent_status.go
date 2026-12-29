package csvmap

import (
	"fmt"
	"strconv"
	"time"

	"github.com/drzero42/nexorious/internal/enum"
	"github.com/drzero42/nexorious/internal/services/importmodel"
)

func readIndependentStatus(g *importmodel.Game, rec []string, idx map[string]int, columns *IndependentStatusColumns) error {
	if columns == nil {
		return nil
	}
	var err error
	g.CompletionType, err = readStatusEnum[enum.CompletionType](rec, idx, columns.CompletionType, enum.CompletionTypeUnclassified)
	if err != nil {
		return err
	}
	g.CompletionStatus, err = readStatusEnum[enum.CompletionStatus](rec, idx, columns.CompletionStatus, enum.CompletionStatusUnknown)
	if err != nil {
		return err
	}
	g.Mastery, err = readStatusEnum[enum.Mastery](rec, idx, columns.Mastery, "")
	if err != nil {
		return err
	}
	g.LegacyPlayStatus, err = readStatusEnum[enum.PlayStatus](rec, idx, columns.LegacyPlayStatus, "")
	if err != nil {
		return err
	}
	if _, ok := idx[normKey(columns.Retired)]; columns.Retired != "" && ok {
		retired := false
		if value := cell(rec, idx, columns.Retired); value != "" {
			retired, err = strconv.ParseBool(value)
			if err != nil {
				return fmt.Errorf("invalid %s", columns.Retired)
			}
		}
		g.Retired = &retired
	}
	g.CompletedAt, err = readStatusDate(rec, idx, columns.CompletedAt)
	if err != nil {
		return err
	}
	g.RetiredAt, err = readStatusDate(rec, idx, columns.RetiredAt)
	return err
}

type csvStatusEnum interface {
	~string
	Valid() bool
}

func readStatusEnum[T csvStatusEnum](rec []string, idx map[string]int, column string, defaultValue T) (*T, error) {
	if _, ok := idx[normKey(column)]; column == "" || !ok {
		return nil, nil
	}
	value := T(cell(rec, idx, column))
	if value == "" {
		value = defaultValue
	}
	if value == "" {
		return nil, nil
	}
	if !value.Valid() {
		return nil, fmt.Errorf("invalid %s", column)
	}
	return &value, nil
}

func readStatusDate(rec []string, idx map[string]int, column string) (*time.Time, error) {
	raw := cell(rec, idx, column)
	if raw == "" {
		return nil, nil
	}
	date, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil, fmt.Errorf("invalid %s", column)
	}
	date = date.UTC()
	return &date, nil
}

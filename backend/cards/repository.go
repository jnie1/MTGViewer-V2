package cards

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jnie1/MTGViewer-V2/database"
)

func InsertCards(ctx context.Context, scryfallOracles []ScryfallOracleObj) error {
	db := database.Instance()

	var vals []string
	var args []any
	i := 0

	for _, id := range scryfallOracles {
		vals = append(vals, fmt.Sprintf("($%d::uuid, $%d::uuid)", i+1, i+2))
		args = append(args, id.ScryfallId, id.OracleId)
		i += 2
	}

	_, err := db.ExecContext(ctx, `
		MERGE INTO cards AS c
		USING (VALUES `+strings.Join(vals, ",")+`) AS os (scryfall_id, oracle_id)
		ON c.scryfall_id = os.scryfall_id
		WHEN NOT MATCHED THEN
			INSERT (scryfall_id, oracle_id) VALUES (os.scryfall_id, os.oracle_id);`, args...)

	return err
}

func CleanupCards(ctx context.Context) error {
	db := database.Instance()
	_, err := db.ExecContext(ctx, `
		DELETE FROM cards c
		WHERE NOT EXISTS (SELECT 1 FROM card_deposits cd WHERE cd.scryfall_id = c.scryfall_id)
			AND NOT EXISTS (SELECT 1 FROM transactions t WHERE t.scryfall_id = c.scryfall_id)`)
	return err
}

func GetLogScryfallIds(ctx context.Context) (uuid.UUIDs, error) {
	db := database.Instance()

	row, err := db.QueryContext(ctx, `
		SELECT DISTINCT scryfall_id
		FROM transactions;`)

	if err != nil {
		return nil, err
	}

	defer row.Close()
	ids := uuid.UUIDs{}

	for row.Next() {
		id := uuid.Nil
		if err := row.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return ids, nil
}

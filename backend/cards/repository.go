package cards

import (
	"context"
	"fmt"
	"strings"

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
		USING (VALUES `+strings.Join(vals, ",")+`) AS ds (scryfall_id, oracle_id)
		ON c.scryfall_id = ds.scryfall_id
		WHEN NOT MATCHED THEN
			INSERT (scryfall_id, oracle_id) VALUES (ds.scryfall_id, ds.oracle_id);`, args...)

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

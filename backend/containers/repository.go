package containers

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jnie1/MTGViewer-V2/database"
	"github.com/lib/pq"

	"github.com/jnie1/MTGViewer-V2/cards"
)

func GetAllocations(ctx context.Context) ([]ContainerAllocation, error) {
	db := database.Instance()

	row, err := db.QueryContext(ctx, `
		SELECT c.container_id, COALESCE(SUM(cd.amount), 0) AS used, c.capacity
		FROM containers c
		LEFT JOIN card_deposits cd ON c.container_id = cd.container_id
		GROUP BY c.container_id`)

	if err != nil {
		return nil, err
	}

	defer row.Close()
	var allocations []ContainerAllocation

	for row.Next() {
		var allocation ContainerAllocation
		if err := row.Scan(&allocation.ContainerId, &allocation.Used, &allocation.Capacity); err != nil {
			return nil, err
		}
		allocations = append(allocations, allocation)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return allocations, nil
}

func GetContainers(ctx context.Context) ([]Container, error) {
	db := database.Instance()

	row, err := db.QueryContext(ctx, `
		SELECT c.container_id, c.container_name,  COALESCE(SUM(cd.amount), 0) AS used, c.capacity
		FROM containers c
		LEFT JOIN card_deposits cd ON c.container_id = cd.container_id
		GROUP BY c.container_id
		ORDER BY sort_order`)

	if err != nil {
		return nil, err
	}

	defer row.Close()
	var containers []Container

	for row.Next() {
		var container Container
		if err := row.Scan(&container.ContainerId, &container.Name, &container.Used, &container.Capacity); err != nil {
			return nil, err
		}
		containers = append(containers, container)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return containers, nil
}

func GetContainer(ctx context.Context, containerId int) (ContainerEntry, error) {
	db := database.Instance()

	row := db.QueryRowContext(ctx, `
		SELECT c.container_name, COALESCE(SUM(cd.amount), 0) AS used, c.capacity, c.deletion_mark
		FROM containers c
		LEFT JOIN card_deposits cd ON c.container_id = cd.container_id
		WHERE c.container_id = $1
		GROUP BY c.container_id
		LIMIT 1;`, containerId)

	var container ContainerEntry
	err := row.Scan(&container.Name, &container.Used, &container.Capacity, &container.IsDeleted)

	return container, err
}

func GetContainerPreviews(ctx context.Context, containerIds []int) ([]ContainerPreview, error) {
	db := database.Instance()

	row, err := db.QueryContext(ctx, `
		SELECT c.container_id, c.container_name, c.sort_order
		FROM containers c
		WHERE c.container_id = ANY($1);`, pq.Array(containerIds))

	if err != nil {
		return nil, err
	}

	defer row.Close()
	var containers []ContainerPreview

	for row.Next() {
		var container ContainerPreview
		if err := row.Scan(&container.ContainerId, &container.Name, &container.SortOrder); err != nil {
			return nil, err
		}
		containers = append(containers, container)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return containers, err
}

func GetAmounts(ctx context.Context, containerId int) ([]cards.CardAmountPreview, error) {
	db := database.Instance()

	row, err := db.QueryContext(ctx, `
		SELECT cd.scryfall_id, c.oracle_id, cd.amount
		FROM card_deposits cd
		JOIN cards c ON c.scryfall_id = cd.scryfall_id
		WHERE container_id = $1`, containerId)

	if err != nil {
		return nil, err
	}

	defer row.Close()
	var amounts []cards.CardAmountPreview

	for row.Next() {
		var amount cards.CardAmountPreview
		if err := row.Scan(&amount.ScryfallId, &amount.OracleId, &amount.Amount); err != nil {
			return nil, err
		}
		amounts = append(amounts, amount)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return amounts, nil
}

func FindExcessDeposits(ctx context.Context, count int) ([]CardDeposit, error) {
	db := database.Instance()

	row, err := db.QueryContext(ctx, `
		SELECT cd.container_id, cd.scryfall_id, c.oracle_id, cd.amount
		FROM card_deposits cd
		JOIN cards c ON c.scryfall_id = cd.scryfall_id
		WHERE c.oracle_id IN (
			SELECT c2.oracle_id
			FROM cards c2
			JOIN card_deposits cd2 ON cd2.scryfall_id = c2.scryfall_id
			GROUP BY c2.oracle_id
			HAVING SUM(cd2.amount) > $1
		);`, count)

	if err != nil {
		return nil, err
	}

	defer row.Close()
	var deposits []CardDeposit

	for row.Next() {
		var deposit CardDeposit
		if err := row.Scan(&deposit.ContainerId, &deposit.ScryfallId, &deposit.OracleId, &deposit.Amount); err != nil {
			return nil, err
		}
		deposits = append(deposits, deposit)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return deposits, nil
}

func SearchDeposits(ctx context.Context, scryfallIds uuid.UUIDs) ([]CardDeposit, error) {
	db := database.Instance()

	row, err := db.QueryContext(ctx, `
		SELECT cd.container_id, cd.scryfall_id, c.oracle_id, cd.amount
		FROM card_deposits AS cd
		JOIN cards c ON c.scryfall_id = cd.scryfall_id
		WHERE cd.scryfall_id = ANY($1);`, pq.Array(scryfallIds))

	if err != nil {
		return nil, err
	}

	defer row.Close()
	var deposits []CardDeposit

	for row.Next() {
		var deposit CardDeposit
		if err := row.Scan(&deposit.ContainerId, &deposit.ScryfallId, &deposit.OracleId, &deposit.Amount); err != nil {
			return nil, err
		}
		deposits = append(deposits, deposit)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return deposits, nil
}

func SearchDepositsByOracleId(ctx context.Context, oracleIds uuid.UUIDs) ([]CardDeposit, error) {
	db := database.Instance()

	row, err := db.QueryContext(ctx, `
		SELECT cd.container_id, cd.scryfall_id, c.oracle_id, cd.amount
		FROM card_deposits AS cd
		JOIN cards c ON c.scryfall_id = cd.scryfall_id
		WHERE c.oracle_id = ANY($1);`, pq.Array(oracleIds))

	if err != nil {
		return nil, err
	}

	defer row.Close()
	var deposits []CardDeposit

	for row.Next() {
		var deposit CardDeposit
		if err := row.Scan(&deposit.ContainerId, &deposit.ScryfallId, &deposit.OracleId, &deposit.Amount); err != nil {
			return nil, err
		}
		deposits = append(deposits, deposit)
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return deposits, nil
}

func AddContainer(ctx context.Context, container ContainerEntry) error {
	db := database.Instance()

	_, err := db.ExecContext(ctx, `
		INSERT INTO containers (container_name, capacity, deletion_mark) 
		VALUES ($1, $2, FALSE);`, container.Name, container.Capacity)

	return err
}

func UpdateContainer(ctx context.Context, containerId int, container ContainerEntry) error {
	db := database.Instance()

	_, err := db.ExecContext(ctx, `
		UPDATE containers
		SET container_name = $2, capacity = $3, deletion_mark = $4
		WHERE container_id = $1;`, containerId, container.Name, container.Capacity, container.IsDeleted)

	return err
}

func UpdateDeposits(ctx context.Context, changes []ContainerChanges) error {
	db := database.Instance()

	var vals []string
	var args []any
	i := 0

	for _, change := range changes {
		for _, request := range change.Requests {
			vals = append(vals, fmt.Sprintf("($%d, $%d::uuid, $%d::uuid, $%d)", i+1, i+2, i+3, i+4))
			args = append(args, change.ContainerId, request.ScryfallId, request.OracleId, request.Delta)
			i += 4
		}
	}

	_, err := db.ExecContext(ctx, `
		MERGE INTO card_deposits AS cd
		USING (VALUES `+strings.Join(vals, ",")+`) AS ds (container_id, scryfall_id, oracle_id, delta)
		ON cd.container_id = ds.container_id AND cd.scryfall_id = ds.scryfall_id
		WHEN NOT MATCHED THEN
			INSERT (container_id, scryfall_id, oracle_id, amount) VALUES (ds.container_id, ds.scryfall_id, ds.oracle_id, ds.delta)
		WHEN MATCHED AND cd.amount + ds.delta > 0 THEN
			UPDATE SET amount = cd.amount + ds.delta
		WHEN MATCHED THEN
			DELETE;`, args...)

	return err
}

func DeleteContainer(ctx context.Context, containerId int) error {
	db := database.Instance()

	_, err := db.ExecContext(ctx, `
		DELETE FROM containers
		WHERE container_id = $1;`, containerId)

	return err
}

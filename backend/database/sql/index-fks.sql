-- deploy

CREATE INDEX deposits_scryfall_fk ON card_deposits(scryfall_id);
CREATE INDEX deposits_container_fk ON card_deposits(container_id);

CREATE INDEX transactions_group_fk ON transactions(log_group_id);
CREATE INDEX transactions_scryfall_fk ON transactions(scryfall_id);

CREATE INDEX transactions_from_fk ON transactions(from_container_id) WHERE from_container_id IS NOT NULL;
CREATE INDEX transactions_to_fk ON transactions(to_container_id) WHERE to_container_id IS NOT NULL;

-- rollback

DROP INDEX deposits_scryfall_fk;
DROP INDEX deposits_container_fk;

DROP INDEX transactions_group_fk;
DROP INDEX transactions_scryfall_idx;

DROP INDEX transactions_from_fk;
DROP INDEX transactions_to_fk;


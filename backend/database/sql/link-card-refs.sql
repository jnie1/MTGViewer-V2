-- deploy

ALTER TABLE transactions
    ADD CONSTRAINT card_fk
    FOREIGN KEY (scryfall_id) REFERENCES cards(scryfall_id)
    ON DELETE CASCADE;

ALTER TABLE card_deposits
    ADD CONSTRAINT card_fk
    FOREIGN KEY (scryfall_id) REFERENCES cards(scryfall_id)
    ON DELETE CASCADE,
    DROP COLUMN oracle_id;

-- rollback

ALTER TABLE transactions
    DROP CONSTRAINT card_fk;

ALTER TABLE card_deposits
    DROP CONSTRAINT card_fk,
    ADD COLUMN oracle_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000'::uuid;

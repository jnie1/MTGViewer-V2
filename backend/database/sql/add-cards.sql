-- deploy

CREATE TABLE cards (
    card_id SERIAL PRIMARY KEY,
	scryfall_id UUID UNIQUE NOT NULL,
    oracle_id UUID NOT NULL
);

INSERT INTO cards (scryfall_id, oracle_id)
SELECT DISTINCT scryfall_id, oracle_id
FROM card_deposits;

-- rollback

DROP TABLE cards;

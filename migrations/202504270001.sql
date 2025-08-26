DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'uint256') THEN
        CREATE DOMAIN UINT256 AS NUMERIC
            CHECK (VALUE >= 0 AND VALUE < POWER(CAST(2 AS NUMERIC), CAST(256 AS NUMERIC)) AND SCALE(VALUE) = 0);
    ELSE
        ALTER DOMAIN UINT256 DROP CONSTRAINT uint256_check;
        ALTER DOMAIN UINT256 ADD
            CHECK (VALUE >= 0 AND VALUE < POWER(CAST(2 AS NUMERIC), CAST(256 AS NUMERIC)) AND SCALE(VALUE) = 0);
   END IF;
END $$;


CREATE TABLE IF NOT EXISTS block_headers (
    hash  VARCHAR PRIMARY KEY,
    parent_hash VARCHAR NOT NULL UNIQUE,
    number UINT256 NOT NULL UNIQUE,
    timestamp INTEGER NOT NULL UNIQUE CHECK(timestamp > 0),
    rlp_bytes VARCHAR NOT NULL
);
CREATE INDEX IF NOT EXISTS block_headers_number ON block_headers(number);


CREATE TABLE IF NOT EXISTS contract_events (
    guid             VARCHAR PRIMARY KEY,
    block_hash       VARCHAR NOT NULL REFERENCES block_headers(hash) ON DELETE CASCADE,
    contract_address VARCHAR NOT NULL,
    transaction_hash VARCHAR NOT NULL,
    log_index        INTEGER NOT NULL,
    event_signature  VARCHAR NOT NULL,
    timestamp        INTEGER NOT NULL CHECK (timestamp > 0),
    rlp_bytes        VARCHAR NOT NULL
);
CREATE INDEX IF NOT EXISTS contract_events_block_hash ON contract_events(block_hash);
CREATE INDEX IF NOT EXISTS contract_events_event_signature ON contract_events(event_signature);
CREATE INDEX IF NOT EXISTS contract_events_contract_address ON contract_events(contract_address);



CREATE TABLE IF NOT EXISTS event_blocks(
   guid        VARCHAR PRIMARY KEY,
   hash        VARCHAR NOT NULL,
   parent_hash VARCHAR NOT NULL,
   number      UINT256 NOT NULL,
   timestamp   INTEGER NOT NULL CHECK (timestamp > 0)
);
CREATE INDEX IF NOT EXISTS event_blocks_timestamp ON event_blocks(timestamp);
CREATE INDEX IF NOT EXISTS event_blocks_number ON event_blocks(number);


CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    address VARCHAR(42)  NOT NULL UNIQUE,
    st_amount NUMERIC(78, 0) NOT NULL,
    pending_amount NUMERIC(78, 0) DEFAULT 0,
    stake_time INTEGER,
    last_updated INTEGER 
);

CREATE TABLE IF NOT EXISTS pools (
    id SERIAL PRIMARY KEY,
    token_address VARCHAR(42) NOT NULL UNIQUE,
    pool_weight INTEGER,
    min_deposit_amount UINT256,
    last_reward_block INTEGER ,
    unstake_locked_blocks INTEGER
);



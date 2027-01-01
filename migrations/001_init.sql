CREATE TABLE users (
    id              INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    discord_id      TEXT NOT NULL UNIQUE,
    nom             TEXT NOT NULL,
    role            TEXT NOT NULL DEFAULT 'default' CHECK(role IN ('admin', 'booster', 'default')),
    creation_date   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE comptes (
    id              INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pays            TEXT,
    pseudo          TEXT NOT NULL,
    tag             TEXT NOT NULL,
    puuid           TEXT UNIQUE,
    riot_login      TEXT NOT NULL UNIQUE,
    riot_password   BYTEA NOT NULL,
    rang            TEXT NOT NULL,
    rr              INT NOT NULL DEFAULT 0 CHECK(rr BETWEEN 0 AND 100),
    acte            TEXT,
    status          TEXT NOT NULL DEFAULT('disponible') CHECK(status IN ('disponible', 'attribue', 'termine', 'vendu', 'vole')),
    creation_date   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (pseudo, tag)
);

CREATE TABLE sessions (
    id          INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    compte_id   INT NOT NULL REFERENCES comptes(id),
    booster_id  INT NOT NULL REFERENCES users(id),
    rang_debut  TEXT NOT NULL,
    rr_debut    INT NOT NULL CHECK(rr_debut BETWEEN 0 AND 100),
    rang_fin    TEXT,
    rr_fin      INT CHECK(rr_fin BETWEEN 0 AND 100),
    debut       TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    fin         TIMESTAMPTZ,
    CHECK (fin IS NULL OR (rang_fin IS NOT NULL AND rr_fin IS NOT NULL))
);

CREATE UNIQUE INDEX un_compte_par_booster
    ON sessions (booster_id) WHERE fin IS NULL;

CREATE UNIQUE INDEX un_booster_par_compte
    ON sessions (compte_id) WHERE fin IS NULL;

CREATE TABLE parties ( 
    id          INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_id  INT NOT NULL REFERENCES sessions(id),
    match_id    TEXT NOT NULL,
    time_ms     INT NOT NULL CHECK(time_ms >= 0),
    rr_bonus    INT NOT NULL,
    date_joue   TIMESTAMPTZ NOT NULL,
    UNIQUE (session_id, match_id)
);
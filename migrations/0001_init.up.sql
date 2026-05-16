CREATE TABLE IF NOT EXISTS items (
    id          BIGSERIAL PRIMARY KEY,
    type        TEXT NOT NULL CHECK (type IN ('income', 'expense')),
    amount      NUMERIC(20, 4) NOT NULL CHECK (amount > 0),
    category    TEXT NOT NULL CHECK (length(category) > 0),
    date        TIMESTAMPTZ NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS items_date_idx       ON items (date DESC);
CREATE INDEX IF NOT EXISTS items_category_idx   ON items (category);
CREATE INDEX IF NOT EXISTS items_type_idx       ON items (type);

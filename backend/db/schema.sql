-- Transactions table for SharkFinance
CREATE TABLE IF NOT EXISTS transactions (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    date        TEXT NOT NULL,
    description TEXT NOT NULL,
    debit       REAL,
    credit      REAL,
    amount      REAL NOT NULL,
    category    TEXT NOT NULL
);

-- Indices for faster querying and sorting
CREATE INDEX IF NOT EXISTS idx_transactions_date ON transactions(date);
CREATE INDEX IF NOT EXISTS idx_transactions_category ON transactions(category);

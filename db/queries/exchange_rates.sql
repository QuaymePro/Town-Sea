-- Stage-02: exchange rate queries for read-time display conversion.
-- Converted values are never written back to properties.

-- name: GetExchangeRate :one
SELECT base_currency, target_currency, rate, as_of
FROM exchange_rates
WHERE base_currency = $1 AND target_currency = $2
LIMIT 1;

-- name: ListExchangeRates :many
SELECT base_currency, target_currency, rate, as_of
FROM exchange_rates
ORDER BY base_currency ASC, target_currency ASC;

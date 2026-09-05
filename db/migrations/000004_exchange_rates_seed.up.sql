-- Stage-02: seed placeholder exchange rates (manually-inserted, sufficient to
-- prove conversion logic end-to-end). Wiring a live rates provider is deferred.
-- Rates are illustrative, not market-accurate.

INSERT INTO exchange_rates (base_currency, target_currency, rate) VALUES
    ('USD', 'EUR', 0.92),
    ('USD', 'GBP', 0.79),
    ('USD', 'NGN', 1550.00),
    ('EUR', 'USD', 1.09),
    ('EUR', 'GBP', 0.86),
    ('GBP', 'USD', 1.27),
    ('GBP', 'EUR', 1.17),
    ('EUR', 'NGN', 1685.00),
    ('NGN', 'USD', 0.00065)
ON CONFLICT (base_currency, target_currency) DO UPDATE
    SET rate = EXCLUDED.rate, as_of = now();

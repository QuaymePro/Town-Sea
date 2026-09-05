DELETE FROM exchange_rates
WHERE (base_currency, target_currency) IN (
    ('USD', 'EUR'),
    ('USD', 'GBP'),
    ('USD', 'NGN'),
    ('EUR', 'USD'),
    ('EUR', 'GBP'),
    ('GBP', 'USD'),
    ('GBP', 'EUR'),
    ('EUR', 'NGN'),
    ('NGN', 'USD')
);

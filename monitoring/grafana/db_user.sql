-- Пользователь БД для Grafana: может только читать таблицу cells.
-- Дашборды открыты без входа, а через источник данных можно выполнить произвольный SQL,
-- поэтому у пользователя нет прав на запись и на остальные таблицы.
-- Скрипт можно запускать повторно. Имя и пароль - monitoring/grafana/db.env.
\getenv reader GRAFANA_DB_USER
\getenv reader_password GRAFANA_DB_PASSWORD

SELECT format('CREATE ROLE %I', :'reader')
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = :'reader') \gexec

ALTER ROLE :"reader" LOGIN PASSWORD :'reader_password'
    NOSUPERUSER NOCREATEDB NOCREATEROLE CONNECTION LIMIT 10;
ALTER ROLE :"reader" SET default_transaction_read_only = on;
ALTER ROLE :"reader" SET statement_timeout = '10s';

GRANT SELECT ON cells TO :"reader";

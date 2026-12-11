-- Создание таблицы для хранения информации о балансе баллов пользователей

CREATE TABLE public.user_balances (
    user_id BIGINT PRIMARY KEY REFERENCES users(id),
    current FLOAT NOT NULL DEFAULT 0.0,
    withdrawn FLOAT NOT NULL DEFAULT 0.0
);

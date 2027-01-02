-- Создание таблицы для хранения информации о балансе баллов пользователей

CREATE TABLE public.user_balances (
    user_id BIGINT PRIMARY KEY REFERENCES users(id),
    current BIGINT NOT NULL DEFAULT 0,
    withdrawn BIGINT NOT NULL DEFAULT 0
);

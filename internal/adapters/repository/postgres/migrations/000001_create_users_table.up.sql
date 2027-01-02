-- Создание таблицы для хранения информации о юзере

CREATE TABLE public.users (
    id BIGINT primary key generated always as identity,
    login VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

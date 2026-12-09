-- Создание таблицы для хранения информации о юзере

CREATE TABLE public.users (
    id INT primary key generated always as identity,
    login VARCHAR(50) NOT NULL UNIQUE,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX users_login_idx ON public.users(login);

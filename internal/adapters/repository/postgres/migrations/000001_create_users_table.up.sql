-- Создание таблицы для хранения информации о юзере

CREATE TABLE public.users (
    id INT PRIMARY KEY,
    login VARCHAR(50) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX users_login_idx ON public.users(login);

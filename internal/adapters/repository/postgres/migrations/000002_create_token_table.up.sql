-- Создание таблицы для хранения токенов пользователей

CREATE TABLE public.user_tokens (
    user_id BIGINT UNIQUE NOT NULL,
    token VARCHAR(255) UNIQUE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES public.users(id)
);

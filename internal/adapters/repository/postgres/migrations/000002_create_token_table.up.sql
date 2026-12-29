-- Создание таблицы для хранения токенов пользователей

CREATE TABLE public.user_tokens (
    user_id BIGINT UNIQUE NOT NULL,
    token VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES public.users(id)
);

CREATE INDEX user_token_idx ON public.user_tokens(token);

-- Создание таблицы для взаимодействия с баллами

CREATE TABLE public.withdrawals (
    id BIGINT primary key generated always as identity,
    user_id BIGINT UNIQUE NOT NULL,
    "order" VARCHAR(255) NOT NULL UNIQUE,
    "sum" BIGINT NOT NULL,
    processed_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES public.users(id)
);

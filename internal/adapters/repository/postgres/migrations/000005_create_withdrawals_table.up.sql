-- Создание таблицы для взаимодействия с баллами

CREATE TABLE public.withdrawals (
    id INT primary key generated always as identity,
    user_id INT REFERENCES users(id),
    "order" VARCHAR(255) NOT NULL UNIQUE,
    "sum" FLOAT NOT NULL,
    processed_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

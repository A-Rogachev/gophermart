-- Создание таблицы для хранения информации о заказах пользователей

CREATE TABLE public.orders (
    id INT primary key generated always as identity,
    number VARCHAR(255) NOT NULL UNIQUE,
    user_id INT NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

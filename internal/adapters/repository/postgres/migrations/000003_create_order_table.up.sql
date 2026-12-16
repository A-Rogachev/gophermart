-- Создание таблицы для хранения информации о заказах пользователей

CREATE TABLE public.orders (
    id INT primary key generated always as identity,
    number VARCHAR(255) NOT NULL UNIQUE,
    status VARCHAR(50) NOT NULL DEFAULT 'NEW',
    accrual FLOAT,
    at_work_until TIMESTAMPTZ DEFAULT NULL,
    user_id INT NOT NULL,
    uploaded_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,


    CONSTRAINT valid_status
        CHECK (status IN ('NEW', 'PROCESSING', 'INVALID', 'PROCESSED'))
);

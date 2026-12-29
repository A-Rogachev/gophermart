-- Создание таблицы для хранения информации о заказах пользователей

CREATE TABLE public.orders (
    id BIGINT primary key generated always as identity,
    number VARCHAR(255) NOT NULL UNIQUE,
    status VARCHAR(50) NOT NULL DEFAULT 'NEW',
    accrual BIGINT,
    at_work_until TIMESTAMPTZ DEFAULT NULL,
    user_id BIGINT NOT NULL,
    uploaded_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES public.users(id),

    CONSTRAINT valid_status
        CHECK (status IN ('NEW', 'PROCESSING', 'INVALID', 'PROCESSED'))
);

CREATE INDEX orders_desc_idx ON public.orders(user_id, uploaded_at DESC)

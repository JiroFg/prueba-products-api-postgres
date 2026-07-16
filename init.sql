CREATE TABLE productos (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    price NUMERIC(10,2) NOT NULL,
    stock INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

INSERT INTO productos (name, price, stock) VALUES
    ('Laptop', 1299.99, 10),
    ('Keyboard', 49.99, 50),
    ('Mouse', 24.99, 100),
    ('Monitor', 299.99, 15);
CREATE TABLE orders (
    id integer PRIMARY KEY,
    customer text NOT NULL,
    total numeric(8, 2) NOT NULL,
    status text NOT NULL,
    reported_at timestamptz
);
INSERT INTO orders (id, customer, total, status) VALUES
    (1001, 'Ana', 24.50, 'paid'),
    (1002, 'Luis', 8.00, 'paid'),
    (1003, 'Mei', 61.20, 'pending'),
    (1004, 'Omar', 17.90, 'pending');

CREATE ROLE checkout LOGIN;
CREATE ROLE report LOGIN;
GRANT SELECT, INSERT, UPDATE ON orders TO checkout, report;

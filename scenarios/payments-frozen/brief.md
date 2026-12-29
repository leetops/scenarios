Since 02:00 nobody can pay. The `checkout` service sends the payment to PostgreSQL and waits forever. The database is running and still answers when you read the `orders` table.

Make payments work again. Do not restart the database: the shop would lose its connection. Open it with `psql`.

Desde las 02:00 nadie puede pagar. El servicio `checkout` envía el pago a PostgreSQL y se queda esperando para siempre. La base de datos funciona y todavía responde cuando lees la tabla `orders`.

Haz que los pagos funcionen otra vez. No reinicies la base de datos: la tienda perdería su conexión. Ábrela con `psql`.

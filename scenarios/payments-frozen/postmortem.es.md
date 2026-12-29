**Qué pasó.** El reporte nocturno abrió una transacción, actualizó todos los pedidos y nunca la terminó. PostgreSQL conserva los bloqueos de una transacción hasta que termina, así que cada pago tenía que esperar al reporte. Leer no necesita esos bloqueos, y por eso la base de datos parecía sana.

**Cómo verlo.** En `pg_stat_activity`, `checkout` esperaba un bloqueo y `report` estaba `idle in transaction`. `pg_blocking_pids(pid)` dice qué sesión bloquea a otra.

**La solución.** Termina solo esa sesión: `SELECT pg_terminate_backend(<pid>)`. Sus cambios se deshacen y los pagos continúan. Reiniciar la base de datos también libera el bloqueo, pero desconecta a todos.

**Prevención.** Configura `idle_in_transaction_session_timeout` para que PostgreSQL termine solo estas sesiones. Mantén cortas las transacciones y nunca esperes algo externo dentro de una.

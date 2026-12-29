**What happened.** The nightly report opened a transaction, updated every order and never finished it. PostgreSQL keeps the locks of a transaction until it ends, so each payment had to wait for the report. Reading does not need those locks, and that is why the database looked healthy.

**How to see it.** In `pg_stat_activity`, `checkout` was waiting for a lock and `report` was `idle in transaction`. `pg_blocking_pids(pid)` gives the session that blocks another one.

**The fix.** End only that session: `SELECT pg_terminate_backend(<pid>)`. Its changes are undone and the payments continue. Restarting the database also releases the lock, but it disconnects everyone.

**Prevention.** Set `idle_in_transaction_session_timeout`, so that PostgreSQL ends these sessions by itself. Keep transactions short, and never wait for something external inside one.

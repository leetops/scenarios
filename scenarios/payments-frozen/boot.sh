#!/bin/sh
# The fault lives in a database session, so it is created when the container starts.
service postgresql start >/dev/null

# session <user> <sql> keeps a connection open after its statements, like an
# application does.
session() {
    { echo "$2"; exec sleep infinity; } |
        runuser -u "$1" -- env PGAPPNAME="$1" psql --quiet --no-psqlrc >/dev/null 2>&1 &
}
wait_for() {
    until [ "$(psql --no-psqlrc --tuples-only --no-align --command "SELECT count(*) FROM pg_stat_activity WHERE $1")" = 1 ]; do
        sleep 0.1
    done
}

# The report marks the orders and never ends its transaction.
session report "BEGIN; UPDATE orders SET reported_at = now();"
wait_for "usename = 'report' AND state = 'idle in transaction'"
session checkout "UPDATE orders SET status = 'paid' WHERE id = 1003;"
wait_for "usename = 'checkout' AND wait_event_type = 'Lock'"

rm -f "$0" && exec sleep infinity

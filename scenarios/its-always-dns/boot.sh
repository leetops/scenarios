#!/bin/sh
# Docker writes the DNS files when the container starts, so the fault is
# created then.
echo 'nameserver 127.0.0.1' > /etc/resolv.conf
cat >> /etc/hosts <<'HOSTS'

# temporary, remove after the migration
127.0.0.10 db.harbor.internal
HOSTS

dnsmasq
python3 /opt/database/database.py &
service shop start >/dev/null

rm -f "$0" && exec sleep infinity

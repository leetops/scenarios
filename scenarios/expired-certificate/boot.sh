#!/bin/sh
# Certificates depend on the date, so they are created when the container starts.
set -e
name=shop.harbor.internal
tls=/etc/harbor/tls
work=$(mktemp -d)
mkdir -p "$tls" /var/log/harbor

openssl req -x509 -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -days 3650 \
    -subj "/O=Harbor Coffee/CN=Harbor internal CA" \
    -keyout "$work/ca.key" -out /etc/harbor/ca.crt 2>/dev/null

# issue <first day> <last day> writes a certificate valid between both dates.
issue() {
    openssl req -newkey ec -pkeyopt ec_paramgen_curve:P-256 -nodes -subj "/CN=$name" \
        -addext "subjectAltName=DNS:$name" -keyout "$tls/shop.key" -out "$work/shop.csr" 2>/dev/null
    openssl x509 -req -in "$work/shop.csr" -copy_extensions copy \
        -CA /etc/harbor/ca.crt -CAkey "$work/ca.key" \
        -not_before "$(date -u -d "$1" +%Y%m%d%H%M%SZ)" -not_after "$(date -u -d "$2" +%Y%m%d%H%M%SZ)" \
        -out "$tls/shop.crt" 2>/dev/null
}

issue '90 days ago' '6 hours ago'
service nginx start >/dev/null

# The renewal job did its part two days ago. Nginx still has the old file in memory.
issue '2 days ago' '88 days'
touch -d '2 days ago' "$tls/shop.key" "$tls/shop.crt"
echo "$(date -d '2 days ago' '+%F 04:00:07') renewed $name, saved in $tls" > /var/log/harbor/renew.log

rm -rf "$work"
rm -f "$0" && exec sleep infinity

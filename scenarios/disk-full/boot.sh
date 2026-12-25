#!/bin/sh
# The fault lives in a running process, so it is created when the container starts.
data=/dev/shm/orders
mkdir -p "$data"
printf 'id,customer,total\n1001,Ana,24.50\n1002,Luis,8.00\n1003,Mei,61.20\n' > "$data/orders.csv"
service orders start >/dev/null
while [ ! -s "$data/orders.log" ]; do sleep 0.1; done

# The log grew until the disk was full, and someone deleted it to make room.
head -c 64M /dev/zero 2>/dev/null >> "$data/orders.log"
rm "$data/orders.log"

rm -f "$0" && exec sleep infinity

#!/bin/sh
service shop start >/dev/null
service nginx start >/dev/null

rm -f "$0" && exec sleep infinity

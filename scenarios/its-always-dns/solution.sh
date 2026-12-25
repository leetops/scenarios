#!/bin/sh
set -e
# Docker mounts /etc/hosts, so the file is rewritten instead of replaced.
fixed=$(grep -v db.harbor.internal /etc/hosts)
echo "$fixed" > /etc/hosts

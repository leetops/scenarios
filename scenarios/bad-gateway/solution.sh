#!/bin/sh
set -e
sed -i 's/127.0.0.1:8000/127.0.0.1:8800/' /etc/nginx/sites-available/harbor.conf
nginx -t
service nginx reload

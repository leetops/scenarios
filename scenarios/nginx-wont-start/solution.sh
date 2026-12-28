#!/bin/sh
set -e
sed -i 's|root /srv/www$|root /srv/www;|' /etc/nginx/sites-available/harbor.conf
nginx -t
service nginx start

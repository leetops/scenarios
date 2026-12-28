#!/bin/sh
# Someone edited the site and lost the semicolon after root.
sed -i 's|root /srv/www;|root /srv/www|' /etc/nginx/sites-available/harbor.conf

# The failed start leaves its trace in the error log, as it would on a server.
if nginx; then
    echo "nginx must not start" >&2
    exit 1
fi

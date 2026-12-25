#!/bin/sh
# The last deploy moved the shop to another port, and nobody told Nginx.
sed -i 's/^port = 8000$/port = 8800/' /etc/shop.conf

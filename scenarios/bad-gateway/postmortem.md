**What happened.** The deploy moved the shop from port 8000 to port 8800 in `/etc/shop.conf`. Nginx kept sending the requests to port 8000, where nothing listens, and answered `502 Bad Gateway`.

**How to see it.** `/var/log/nginx/error.log` says `connect() failed (111: Connection refused)` with the address that it tried, and `ss -ltnp` shows where the shop really listens.

**The fix.** Use the same port on both sides. Changing `proxy_pass` and running `service nginx reload` does it without stopping the web server.

**Prevention.** Keep the port in a single place and generate both files from it. After each deploy, check the page through the proxy, not only the application.

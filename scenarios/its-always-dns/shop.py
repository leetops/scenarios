"""Shop front. It reads the menu from the database on every request."""
import configparser
import http.server
import socket

config = configparser.ConfigParser()
config.read("/etc/shop.conf")
HOST, PORT = config["database"]["host"], config["database"].getint("port")


def menu():
    with socket.create_connection((HOST, PORT), timeout=2) as connection:
        return connection.makefile().read()


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        try:
            status, body = 200, f"Harbor Coffee\n\n{menu()}"
        except OSError as error:
            status, body = 500, f"cannot reach the database {HOST}:{PORT}: {error.strerror or error}\n"
        self.send_response(status)
        self.end_headers()
        self.wfile.write(body.encode())


http.server.ThreadingHTTPServer(("", 8080), Handler).serve_forever()

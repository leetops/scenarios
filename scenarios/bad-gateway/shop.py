"""Shop front, behind Nginx."""
import configparser
import http.server

config = configparser.ConfigParser()
config.read("/etc/shop.conf")
ADDRESS = config["server"]["address"], config["server"].getint("port")


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b"Harbor Coffee\n")


http.server.ThreadingHTTPServer(ADDRESS, Handler).serve_forever()

"""Stands in for the database server, which has its own address."""
import socketserver


class Handler(socketserver.StreamRequestHandler):
    def handle(self):
        self.wfile.write(b"Espresso  2.00\nFlat white  3.20\n")


socketserver.ThreadingTCPServer.allow_reuse_address = True
socketserver.ThreadingTCPServer(("127.0.0.20", 5432), Handler).serve_forever()

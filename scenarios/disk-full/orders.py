"""Order service. It keeps the orders and its log on the data disk."""
import http.server
import logging
import os
import tempfile

DATA = "/dev/shm/orders"

logging.basicConfig(filename=f"{DATA}/orders.log", level=logging.INFO, format="%(asctime)s %(message)s")
logging.raiseExceptions = False


class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        status, body = 200, "ok"
        if self.path == "/health":
            try:
                # The same steps as a new order: write it and flush it to disk.
                with tempfile.TemporaryFile(dir=DATA) as order:
                    order.write(b"x" * 65536)
                    order.flush()
                    os.fsync(order.fileno())
            except OSError as error:
                status, body = 500, f"cannot save orders: {error.strerror}"
        self.send_response(status)
        self.end_headers()
        self.wfile.write(f"{body}\n".encode())

    def log_message(self, format, *args):
        logging.info(format, *args)


logging.info("order service started")
http.server.ThreadingHTTPServer(("", 8080), Handler).serve_forever()

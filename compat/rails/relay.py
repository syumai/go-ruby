"""One local SMTP sink for the Rails integration test."""
from contextlib import contextmanager
from socketserver import StreamRequestHandler, TCPServer
from threading import Thread


class Handler(StreamRequestHandler):
    def handle(self):
        self.connection.settimeout(10)
        self.wfile.write(b"220 localhost\r\n")
        for line in self.rfile:
            if line.startswith(b"QUIT"):
                self.wfile.write(b"221 bye\r\n")
                break
            if line.startswith(b"DATA"):
                self.wfile.write(b"354 send mail\r\n")
                for chunk in self.rfile:
                    if chunk == b".\r\n":
                        break
                    self.server.body.extend(chunk)
            self.wfile.write(b"250 OK\r\n")


@contextmanager
def relay():
    with TCPServer(("127.0.0.1", 0), Handler) as server:
        server.body = bytearray()
        worker = Thread(target=server.serve_forever, daemon=True)
        worker.start()
        try:
            yield server
        finally:
            server.shutdown()
            worker.join()

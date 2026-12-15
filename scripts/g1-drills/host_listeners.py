#!/usr/bin/env python3
"""Host-side G1 listeners: loopback TCP, path Unix sockets and an abstract
Unix socket. Each accepts and immediately closes connections. Writes the
chosen loopback port to the ready file, then runs until killed.

Usage: host_listeners.py READY_FILE TMP_SOCK RUNTIME_SOCK CORE_SOCK ABSTRACT_NAME
"""
import os
import selectors
import socket
import sys

ready, tmp_sock, run_sock, core_sock, abstract = sys.argv[1:6]
sel = selectors.DefaultSelector()

tcp = socket.socket()
tcp.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
tcp.bind(("127.0.0.1", 0))
tcp.listen(16)
sel.register(tcp, selectors.EVENT_READ)

for path in (tmp_sock, run_sock, core_sock):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    s = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
    s.bind(path)
    s.listen(16)
    sel.register(s, selectors.EVENT_READ)

a = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
a.bind("\0" + abstract)
a.listen(16)
sel.register(a, selectors.EVENT_READ)

with open(ready, "w") as fh:
    fh.write(str(tcp.getsockname()[1]))

while True:
    for key, _ in sel.select():
        conn, _ = key.fileobj.accept()
        conn.close()

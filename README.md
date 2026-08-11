# HTTP message tester
An HTTP server that exercises all four message cases:
- Request sent
- Request received
- Response sent
- Response received

Pass args to configure how the server uses the HTTP library - see `./contextblog --help`.

HTTP/2 requires generating a cert and key - see comment in server.

Run client manually, using the command the server prints.

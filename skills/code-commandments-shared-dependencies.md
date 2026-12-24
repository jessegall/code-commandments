---
name: code-commandments-shared-dependencies
description: "Read for PHP work or a Code Commandments finding involving Dependencies — point one way, through contracts at the boundary."
---

# Dependencies — point one way, through contracts at the boundary

## `hand-built-request`

An HTTP request is written by hand as text or onto a socket instead of through an HTTP client

Send an HTTP request through the project's HTTP client, never as text written onto a socket.

## `shared-request-method`

One method sends several outgoing HTTP requests

Build and send each outgoing request in a method of its own, named for the call.

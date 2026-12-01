#!/bin/sh
# The usual wrapper script: run migrations, then start the server.
set -e
/shorty migrate up
/shorty serve

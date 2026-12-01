#!/bin/sh
# Same script, but the last line replaces the shell with shorty.
set -e
/shorty migrate up
exec /shorty serve

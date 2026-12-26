#!/bin/sh
set -e

./app migrate --force

exec "$@"

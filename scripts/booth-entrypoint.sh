#!/bin/sh
# Runs the API and the site side by side in the booth image. If either one
# stops, so does the container, and Docker's restart policy starts both again.
api &
api=$!
node .output/server/index.mjs &
web=$!

stopping=
trap 'stopping=1' TERM INT

while [ -z "$stopping" ] && kill -0 "$api" 2>/dev/null && kill -0 "$web" 2>/dev/null; do
  sleep 1 &
  wait $!
done

kill "$api" "$web" 2>/dev/null
wait "$api" "$web"
[ -n "$stopping" ]

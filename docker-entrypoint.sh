#!/bin/sh
set -e

cd /app

# Start the AxleNote backend service in the background
/usr/local/bin/axlenote-api &
BACKEND_PID=$!

# Start Nginx in the background
nginx -g "daemon off;" &
NGINX_PID=$!

# Exit as soon as either process dies, so the container exits and Docker's
# restart policy can bring it back up (previously a dead backend left nginx
# serving 502s forever)
set +e
wait -n $BACKEND_PID $NGINX_PID
code=$?
set -e

# Stop the remaining process and propagate the exit code
kill $BACKEND_PID $NGINX_PID 2>/dev/null || true
wait $BACKEND_PID $NGINX_PID 2>/dev/null || true

exit $code

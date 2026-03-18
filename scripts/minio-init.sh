#!/bin/sh
set -eu

MC_ALIAS="local"
MINIO_ENDPOINT="http://minio:9000"

until mc alias set "$MC_ALIAS" "$MINIO_ENDPOINT" "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null 2>&1; do
  echo "waiting for minio..."
  sleep 2
done

mc mb --ignore-existing "$MC_ALIAS/$MINIO_BUCKET"

cat > /tmp/cors.json <<CORS
[
  {
    "AllowedHeaders": ["*"],
    "AllowedMethods": ["PUT", "GET", "POST", "HEAD"],
    "AllowedOrigins": ["*"],
    "ExposeHeaders": ["ETag"],
    "MaxAgeSeconds": 3000
  }
]
CORS

if ! mc cors set "$MC_ALIAS/$MINIO_BUCKET" /tmp/cors.json; then
  echo "warning: unable to apply CORS automatically; continue for local validation"
fi

echo "minio initialization finished"

#!/bin/sh
set -e
kubectl patch configmap payments-settings --type merge \
    --patch '{"data": {"DATABASE_URI": null, "DATABASE_URL": "postgres://payments-db:5432/shop"}}'
# The pods read these settings only when they start.
kubectl rollout restart deployment/payments

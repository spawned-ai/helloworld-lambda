"""Spawned hello-world Lambda.

A super-simple JSON API. Works behind a Lambda Function URL or an API Gateway
HTTP API (payload v2): returns plaintext "ok" on /healthz and a small JSON
status payload everywhere else.
"""

import json
import os
import time

# Surface any SPAWNED_ENV_* variables on the response, prefix trimmed.
ENV_PREFIX = "SPAWNED_ENV_"
SERVER = "spawned/helloworld-lambda"


def _spawned_env():
    return {
        key[len(ENV_PREFIX):]: value
        for key, value in sorted(os.environ.items())
        if key.startswith(ENV_PREFIX)
    }


def handler(event, context):
    path = (event or {}).get("rawPath", "/")

    if path == "/healthz":
        return {
            "statusCode": 200,
            "headers": {"Content-Type": "text/plain; charset=utf-8"},
            "body": "ok\n",
        }

    body = {
        "message": "Hello from your lambda.",
        "function": os.environ.get("AWS_LAMBDA_FUNCTION_NAME", ""),
        "version": os.environ.get("AWS_LAMBDA_FUNCTION_VERSION", ""),
        "region": os.environ.get("AWS_REGION", ""),
        "request_id": getattr(context, "aws_request_id", ""),
        "time": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "server": SERVER,
    }

    env = _spawned_env()
    if env:
        body["env"] = env

    return {
        "statusCode": 200,
        "headers": {
            "Content-Type": "application/json",
            "Cache-Control": "no-store",
        },
        "body": json.dumps(body),
    }

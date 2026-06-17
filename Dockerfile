# syntax=docker/dockerfile:1.6
# Builds a Lambda container image. For zip-based deploys (python3.13 runtime)
# just zip lambda_function.py — see the release workflow.
FROM public.ecr.aws/lambda/python:3.13
COPY lambda_function.py ${LAMBDA_TASK_ROOT}/
CMD ["lambda_function.handler"]

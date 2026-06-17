# syntax=docker/dockerfile:1.6
# Builds a Lambda container image. For zip-based deploys (provided.al2023
# runtime) see the `bootstrap` artifact produced by the release workflow.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go index.html ./
ARG IMAGE_REF=ghcr.io/spawned-ai/helloworld-lambda:dev
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w -X main.imageRef=${IMAGE_REF} -X main.version=${VERSION}" \
    -o /out/bootstrap .

FROM public.ecr.aws/lambda/provided:al2023
COPY --from=build /out/bootstrap /var/runtime/bootstrap
ENTRYPOINT ["/var/runtime/bootstrap"]

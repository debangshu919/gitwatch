# syntax=docker/dockerfile:1

FROM golang:1.26.1-alpine AS build
ARG SERVICE
WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod ./
COPY internal ./internal
COPY services ./services

RUN test -n "$SERVICE"
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/service ./services/${SERVICE}

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget \
	&& adduser -D -H -u 65532 gitwatch

COPY --from=build /out/service /usr/local/bin/service

USER gitwatch
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/service"]

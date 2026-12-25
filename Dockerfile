FROM golang:1.27-alpine AS build

RUN apk add --no-cache make git

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .

# Set by CI from the release tag; defaults keep local `docker build` working.
ARG VERSION=dev
ARG COMMIT=unknown
# Static binary (CGO_ENABLED=0 in the Makefile), time zones embedded via time/tzdata.
RUN make build VERSION=${VERSION} COMMIT=${COMMIT}

# Distroless static: CA certificates, /etc/passwd with `nonroot` (65532), no
# shell or package manager. The readiness probe is `/app/jujubot healthcheck`.
FROM gcr.io/distroless/static-debian13:nonroot
ARG VERSION=dev
ARG COMMIT=unknown
LABEL org.opencontainers.image.source="https://github.com/opendwellers/jujubot" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}"
WORKDIR /app
COPY --from=build /app/bin/jujubot /app/jujubot
ENV CONFIG_PATH="/config"
USER nonroot:nonroot
ENTRYPOINT [ "/app/jujubot" ]

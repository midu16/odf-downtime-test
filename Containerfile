# ============================================
# ODF Storage Disruption Test Container
# ============================================
# Measures I/O availability against a Ceph-RBD PVC
# by writing timestamped lines every 10 seconds.
#
# Build:
#   podman build -t odf-downtime-test:latest -f Containerfile .
#
# Push to registry:
#   podman push odf-downtime-test:latest <registry>/odf-downtime-test:latest
# ============================================

# --- Stage 1: Build ---
FROM --platform=$BUILDPLATFORM golang:1.22 AS builder

ARG TARGETARCH
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o /odf-test .

# --- Stage 2: Runtime ---
FROM registry.access.redhat.com/ubi9/ubi-micro:latest

LABEL name="odf-downtime-test" \
      version="1.0" \
      description="ODF storage disruption test for OpenShift clusters" \
      maintainer="Platform Team"

COPY --from=builder /odf-test /usr/local/bin/odf-test

RUN mkdir -p /app/data && \
    chown 1001:0 /app/data && \
    chmod 775 /app/data

USER 1001
WORKDIR /app

ENTRYPOINT ["/usr/local/bin/odf-test"]

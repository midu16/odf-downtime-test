# ODF Storage Disruption Test

Measures I/O downtime against a Ceph-RBD PVC by writing timestamped lines every 10 seconds.

## Build

```bash
cd odf-downtime-test
podman build -t odf-downtime-test:latest -f Containerfile .
podman push odf-downtime-test:latest <REGISTRY>/odf-downtime-test:latest
```

## Deploy

Update the `image:` field in `deployment.yaml` to point to your registry, then:

```bash
oc apply -f deployment.yaml
```

## Monitor

```bash
oc logs -n odf-downtime-test -l app=odf-downtime-monitor -f
```

The output shows a timestamped `[OK]` line every ~10 seconds. When you remove the ODF operator subscription, the `[ERROR]` lines (or silence) mark the start of the I/O outage. The gap between the last `[OK]` and the next successful write is your measured downtime.

## Cleanup

```bash
oc delete -f deployment.yaml
```

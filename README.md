# Devops

A prototype dashboard for KVM hosts and VMs. The backend is a small Go API and the UI is React with Vite. I started it in February 2026 to try out what a day-2 operations UI for virtualisation could look like: VM power actions, snapshots, migration, volume expand, host maintenance mode and a console ticket.

**It doesn't talk to libvirt.** The Go backend keeps everything in memory with a few seeded VMs, hosts and volumes, and changes are lost when it restarts. The power, snapshot and migrate calls just update that in-memory state. The KVM parts of the repo (preflight script, Ansible playbook, systemd unit, nginx config) are about deploying the dashboard onto a KVM host, not managing VMs through libvirt.

## Layout

```
backend/              Go API (net/http, no external dependencies)
src/                  React + TypeScript UI
deploy/scripts/       local deploy, smoke test, KVM preflight, release packaging
deploy/kvm/           systemd unit, nginx config, Ansible playbook, cloud-init template
deploy/kubernetes/    Deployment + Service for the API image
Dockerfile            builds UI and API into one image
```

## Run it locally

Backend:

```bash
make test-backend
make run-backend        # listens on :8080
```

UI, in another terminal:

```bash
npm ci
npm run dev             # http://localhost:5173, calls the API on localhost:8080
```

`make deploy-local` builds the backend, starts it in the background and runs `deploy/scripts/smoke_backend.sh` against it. It writes the pid to `.local-backend.pid` and logs to `.local-backend.log`.

Some quick checks:

```bash
curl -fsS http://localhost:8080/healthz
curl -fsS http://localhost:8080/api/v1/dashboard
curl -fsS -X POST http://localhost:8080/api/v1/vms/vm-1/power \
  -H 'Content-Type: application/json' -d '{"action":"stop"}'
```

The full route list is in [API.md](API.md).

## One container with UI and API

```bash
docker build -t kvm-platform:latest .
docker run --rm -p 8080:8080 kvm-platform:latest
```

The Go binary serves the built UI from `STATIC_DIR`.

## Deploying to a KVM host

1. `make kvm-preflight` checks for `qemu-system-x86_64`, `virsh`, `virt-host-validate`, `bridge`, `/dev/kvm` and the libvirt config.
2. `make package-release` builds the binary and UI and packs them with the systemd and nginx files into `release/kvm-platform-<timestamp>.tar.gz`.
3. Copy the archive to the host and follow [deploy/kvm/README.md](deploy/kvm/README.md), or use the playbook in `deploy/kvm/ansible/` after filling in the inventory.

Addresses in the docs and in `deploy/kvm/hosts.json` are placeholders like `<NODE_1_IP>`.

## Tests

```bash
make test-backend       # Go tests for the API handlers, the in-memory store and config helpers
npm test                # vitest tests for the UI's API client
make deploy-local       # builds and starts the backend, then runs the smoke test
```

## CI

There are two workflows. `ci.yml` runs the Go tests, builds the UI, runs the vitest tests, runs shellcheck on the deploy scripts, and has an e2e job that runs `make deploy-local` and the smoke test. `node.js.yml` is the stock Node.js template workflow and builds the UI on Node 18, 20 and 22.

## Notes

- `backend/internal/config` has helpers for loading a hosts JSON file and parsing `API_KEYS`, but nothing calls them yet. `HOSTS_FILE` and `API_KEYS` in the deployment runbook have no effect on the running server, so there's no auth on the API.
- State is in memory, as mentioned above.
- The Kubernetes manifest deploys only the API image (`backend/Dockerfile`), not the UI, and expects an image named `kvm-api:latest` to be available locally.
- `render.yaml` and `fly.toml` are hosting configs I haven't tried recently.

## TODO

- Wire up libvirt so the VM actions do something real.
- Hook up the API key check and the hosts file loader.
- Persist state somewhere other than memory.

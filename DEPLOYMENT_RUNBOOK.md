# Deployment Runbook (`<DASHBOARD_IP>` dashboard + `<NODE_1_IP>`/`<NODE_2_IP>` KVM hosts)

This is an example deployment flow. Replace all placeholders before deploying.

## Topology
- `<DASHBOARD_IP>` → Dashboard/API server
- `<NODE_1_IP>` → KVM host 1
- `<NODE_2_IP>` → KVM host 2

## 1) Prepare this repo machine

```bash
make test-backend
```

Run preflight checks (informational in non-KVM environments):
```bash
MODE=dashboard make kvm-preflight
MODE=host make kvm-preflight
```

Build the release package:
```bash
make package-release
```

## 2) Configure host inventory
Edit `deploy/kvm/hosts.json` with your final host metadata.

Example addresses to replace:
- `<NODE_1_IP>`
- `<NODE_2_IP>`

## 3) Deploy with Ansible

Update SSH usernames/keys as needed in `deploy/kvm/ansible/inventory.ini`.

Copy release package to Ansible control machine location `/tmp/kvm-platform.tar.gz`:
```bash
cp release/kvm-platform-*.tar.gz /tmp/kvm-platform.tar.gz
```

Run playbook:
```bash
ansible-playbook -i deploy/kvm/ansible/inventory.ini deploy/kvm/ansible/site.yml
```

What this does:
- Installs KVM/libvirt packages on `<NODE_1_IP>`/`<NODE_2_IP>`
- Installs dashboard runtime on `<DASHBOARD_IP>`
- Copies host inventory to `/opt/kvm-platform/config/hosts.json`
- Enables `kvm-platform` service and `nginx`

## 4) Configure production auth (recommended)
On `<DASHBOARD_IP>` edit `/opt/kvm-platform/.env`:

```env
API_KEYS=<API_KEY>:viewer,<API_KEY>:operator,<API_KEY>:admin
HOSTS_FILE=/opt/kvm-platform/config/hosts.json
PORT=8080
STATIC_DIR=/opt/kvm-platform/web
```

Then restart service:
```bash
sudo systemctl restart kvm-platform
```

## 5) Verify deployment
From `<DASHBOARD_IP>`:
```bash
curl -fsS http://127.0.0.1/healthz
curl -fsS http://127.0.0.1/readyz
curl -fsS -H 'X-API-Key: <API_KEY>' http://127.0.0.1/api/v1/dashboard
```

From your laptop/browser:
- Open `http://<DASHBOARD_IP>`

## 6) Troubleshooting
Check service logs:
```bash
sudo journalctl -u kvm-platform -f
sudo journalctl -u nginx -f
```

If dashboard doesn’t show host list, verify:
- `/opt/kvm-platform/config/hosts.json` exists
- `HOSTS_FILE` in `/opt/kvm-platform/.env`
- `sudo systemctl restart kvm-platform`

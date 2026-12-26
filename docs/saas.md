# Google Maps Scraper - SaaS Edition

The SaaS edition is an optional self-hosted Google Maps scraping platform for teams and automation workflows. It adds REST API access, API keys, admin UI, job queue, workers, and cloud deployment on top of the scraper.

## When to Use It

Use the SaaS edition when you need:

- Multiple users or API clients
- API keys for controlled access
- Admin screens for jobs, workers, and settings
- Queue-based scraping with workers
- A deployable scraping API on your own infrastructure

For a single local scrape to CSV or JSON, start with the main README quick start or [recipes](recipes.md).

## Deploy

Requirements: **Docker** installed and running.

The provisioning wizard supports VPS, DigitalOcean, and Hetzner deployments. If you plan to deploy on a new cloud account, using these links helps fund project maintenance:

| Provider | Link |
|---|---|
| DigitalOcean | [Create account / deploy](https://www.digitalocean.com/?refcode=c11136c4693c&utm_campaign=Referral_Invite&utm_medium=Referral_Program&utm_source=badge) |
| Hetzner | [Create account / deploy](https://hetzner.cloud/?ref=ihtQPa0cT18n) |

```bash
# From the root of this fork, after reviewing the script
sh ./PROVISION
```

Walkthroughs:
- [Deploy your own Maps scraping API in 5 minutes](https://gosom.dev/deploy-your-own-maps-scraping-api-in-5-minutes/)
- [Video walkthrough on YouTube](https://www.youtube.com/watch?v=STG9mZw_nac)

The interactive wizard will guide you through:
1. Docker image setup (build your own or use the public image)
2. Cloud provider selection (VPS, DigitalOcean, or Hetzner)
3. Database creation
4. Deployment and admin user creation

State is saved to `~/.gmapssaas/` so you can resume if interrupted.

### Privileged mounts (opt-in)

By default, the wizard container gets only `~/.gmapssaas`. It does not get the host Docker socket or your `~/.ssh` directory. Enable either one explicitly when your deployment needs it:

| Variable | Mounts | Needed for | Risk |
|---|---|---|---|
| `GMAPSSAAS_MOUNT_DOCKER_SOCKET=1` | `/var/run/docker.sock` | Building and pushing your own image (wizard or `update` with registry credentials) | Root-equivalent control of the host Docker daemon |
| `GMAPSSAAS_MOUNT_SSH=1` | `~/.ssh` (read-only) | VPS deployments and updates that use a private key stored in `~/.ssh` | The container can read all your SSH private keys |

```bash
# VPS deploy with a key from ~/.ssh
GMAPSSAAS_MOUNT_SSH=1 sh ./PROVISION

# Build and push your own image during an update
GMAPSSAAS_MOUNT_DOCKER_SOCKET=1 sh ./PROVISION update
```

The `make provision` target accepts the same variables, e.g. `make provision GMAPSSAAS_MOUNT_SSH=1`.

Without the Docker socket, answer **no** to "build and push a new image" and use an existing image such as `ghcr.io/gosom/google-maps-scraper-saas:latest`. The `PROVISION` script already selects this image. DigitalOcean and Hetzner deployments use generated keys, so they need neither mount.

## Update

After the initial deployment, push updates with:

```bash
sh ./PROVISION update
```

When upgrading across the admin two-factor session migration, drain admin traffic from old server instances before running the update. Resume admin traffic on upgraded instances. Admins who signed in within the preceding five minutes must sign in again. Older completed sessions retain their original expiry.

## REST API

All endpoints require an API key (`X-API-Key` header). Create keys from the admin UI.

```bash
# Submit a scrape job
curl -X POST https://your-server/api/v1/scrape \
  -H "X-API-Key: your-api-key" \
  -H "Content-Type: application/json" \
  -d '{"keyword": "restaurants in New York", "lang": "en", "max_depth": 10}'

# List jobs
curl https://your-server/api/v1/jobs?state=completed \
  -H "X-API-Key: your-api-key"

# Get job results
curl https://your-server/api/v1/jobs/{job_id} \
  -H "X-API-Key: your-api-key"
```

Full Swagger docs available at `/swagger/` on your deployed instance.

## Admin UI

Available at `/admin` after login. Manage API keys, provision workers, monitor jobs, and configure 2FA.

## Development

```bash
make saas-dev          # Start local dev environment (Postgres + hot reload)
# Visit http://localhost:8080/admin  (admin / 1234#abcd)

make saas-dev-stop     # Stop
make saas-dev-reset    # Reset all data
```

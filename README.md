# Postier

Self-hosted transactional email. Your application calls an API, Postier builds the email, sends it and tells you what became of it.

> **Not usable yet.** The contracts are in place (API, database, custom resources); the operations answer `501 Not Implemented`. Follow the [milestones](https://github.com/mecanoc/postier/milestones).

## What it will do

- **Two ways in**: an HTTP API, or an SQS queue you already have.
- **Two ways out, per domain**: directly to the mail servers of the recipients, with DKIM and bounce tracking, or through an SMTP relay.
- **A status per recipient**: delivered, deferred, bounced, reported as spam. Through a relay, tracking stops at `relayed`: only the relay knows what follows.
- **Your content or ours**: send the HTML in the request, or name a versioned template. Two separate routes.
- **Safe to retry**: idempotency keys, a suppression list, scheduled sending, a sandbox mode that never sends anything.
- **Signed webhooks**, in the [Standard Webhooks](https://www.standardwebhooks.com) format.
- **Docker or Kubernetes**: one image and PostgreSQL. Redis is optional. On Kubernetes, custom resources can hold the configuration.

## Run it

```bash
docker compose up --build
curl http://localhost:9090/readyz
```

The [wiki](https://github.com/mecanoc/postier/wiki) explains the configuration and the concepts. The API is described in [api/openapi.yaml](api/openapi.yaml).

## Contribute

Read [CONTRIBUTING.md](CONTRIBUTING.md). Report a vulnerability as [SECURITY.md](SECURITY.md) says. Licence: [Apache 2.0](LICENSE).

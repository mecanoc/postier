## Install

> No version is published yet. From a clone of the repository, with an image you built:

```bash
kubectl create secret generic postier --from-literal=DATABASE_URL='postgres://...'
helm install postier charts/postier --set database.existingSecret=postier \
  --set image.repository=registry.example.com/postier --set image.tag=dev
```

The chart needs a PostgreSQL database that already exists. Its settings are described in [values.yaml](https://github.com/mecanoc/postier/blob/main/charts/postier/values.yaml).

## Custom resources

> The definitions are installed, but nothing reads them yet.

| Kind | Same as, in the API |
|---|---|
| `SendingDomain` | `/v1/domains` |
| `SMTPRelay` | `/v1/relays` |
| `EmailTemplate` | `/v1/templates` |
| `WebhookEndpoint` | `/v1/webhooks` |
| `APIKey` | `/v1/api-keys`; the value goes to a Secret |

`kubectl get postier -A` lists them all. What a custom resource holds can no longer be changed through the API.

Helm installs these definitions once and never updates them. Before an upgrade, apply them yourself:

```bash
kubectl apply --server-side -f charts/postier/crds
```

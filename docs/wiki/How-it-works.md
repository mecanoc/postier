> Design of the first version. Not implemented yet.

## The path of an email

1. Your application calls the API, or puts a message in an SQS queue.
2. Postier checks the request, renders the template if there is one, and stores the email in PostgreSQL. Only then does it answer, with an id.
3. A worker signs the email with DKIM and sends it, once per recipient.
4. Each change of status is recorded and sent to your webhooks.

## Direct or relay

Each sending domain uses one of two transports.

| | `direct` | `relay` |
|---|---|---|
| Postier talks to | the mail server of each recipient | your SMTP provider |
| Last good status | `delivered` | `relayed` |
| Late bounces | tracked | only known by the relay |
| You need | port 25 open to the internet, a fixed IP address with a reverse DNS record, and a good reputation | an account at a provider |

Many hosting providers block port 25. When in doubt, start with a relay.

## Status of a recipient

| Status | Meaning | Final |
|---|---|---|
| `pending` | not tried yet | no |
| `deferred` | refused for now, will be tried again | no |
| `delivered` | accepted by the server of the recipient | yes, unless a bounce or a complaint comes later |
| `relayed` | accepted by the relay | yes |
| `bounced` | refused for good by the server of the recipient | yes |
| `failed` | Postier gave up, or the relay refused | yes |
| `suppressed` | not sent: a previous email to this address bounced or was reported | yes |
| `complained` | reported as spam by the recipient | yes |
| `canceled` | canceled before it was sent | yes |

`delivered` does not mean read, nor even placed in the inbox: the server may have filed it as spam.

An email as a whole is `scheduled`, `queued`, `processing`, `completed` or `canceled`. `completed` means that every recipient has a final status, good or bad.

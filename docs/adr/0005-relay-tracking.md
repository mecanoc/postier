# 5. What Postier knows after a relay

With direct delivery, Postier talks to the server of the recipient. It knows whether the message was accepted, and receives the later bounces, because the bounce address is its own.

With a relay, Postier only knows that the relay took the message. The status becomes `relayed` and stays there. The API still returns an id: it gives the history, the attempts and the refusals of the relay.

Reading the bounces or the webhooks of each provider is out of scope.

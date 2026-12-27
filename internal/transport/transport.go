// Package transport hands messages over to other mail servers.
package transport

import "context"

// Message is a signed message for one recipient. One SMTP transaction per recipient gives each its own
// bounce address and its own status. See docs/adr/0004-one-transaction-per-recipient.md.
type Message struct {
	ReturnPath string
	Recipient  string
	MIME       []byte
}

// Outcome is what a server decided.
type Outcome string

// Accepted becomes the status delivered or relayed, Deferred is tried again, Rejected is final.
const (
	Accepted Outcome = "accepted"
	Deferred Outcome = "deferred"
	Rejected Outcome = "rejected"
)

// Result is the answer of the remote server.
type Result struct {
	Outcome      Outcome
	Code         int    // SMTP code, 0 when the server did not answer
	EnhancedCode string // RFC 3463, such as 5.1.1
	Message      string
	RemoteHost   string
}

// Transport is implemented by the direct delivery, by the relays and by the sandbox.
type Transport interface {
	// Send makes one attempt. A refusal or an unreachable server is a Result, not an error:
	// an error means that Postier itself failed, and the attempt does not count.
	Send(ctx context.Context, message Message) (Result, error)
}

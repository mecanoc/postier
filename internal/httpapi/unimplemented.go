package httpapi

import (
	"context"
	"errors"

	"github.com/mecanoc/postier/internal/openapi"
)

var errNotImplemented = errors.New("not implemented")

// Unimplemented answers 501 to every operation. Define the method on Server to replace one of them,
// and leave this file as it is: pull requests written at the same time then never conflict here.
type Unimplemented struct{}

var _ openapi.StrictServerInterface = (*Server)(nil)

// ListAPIKeys is not implemented.
func (Unimplemented) ListAPIKeys(context.Context, openapi.ListAPIKeysRequestObject) (openapi.ListAPIKeysResponseObject, error) {
	return nil, errNotImplemented
}

// CreateAPIKey is not implemented.
func (Unimplemented) CreateAPIKey(context.Context, openapi.CreateAPIKeyRequestObject) (openapi.CreateAPIKeyResponseObject, error) {
	return nil, errNotImplemented
}

// RevokeAPIKey is not implemented.
func (Unimplemented) RevokeAPIKey(context.Context, openapi.RevokeAPIKeyRequestObject) (openapi.RevokeAPIKeyResponseObject, error) {
	return nil, errNotImplemented
}

// ListDomains is not implemented.
func (Unimplemented) ListDomains(context.Context, openapi.ListDomainsRequestObject) (openapi.ListDomainsResponseObject, error) {
	return nil, errNotImplemented
}

// DeleteDomain is not implemented.
func (Unimplemented) DeleteDomain(context.Context, openapi.DeleteDomainRequestObject) (openapi.DeleteDomainResponseObject, error) {
	return nil, errNotImplemented
}

// GetDomain is not implemented.
func (Unimplemented) GetDomain(context.Context, openapi.GetDomainRequestObject) (openapi.GetDomainResponseObject, error) {
	return nil, errNotImplemented
}

// PutDomain is not implemented.
func (Unimplemented) PutDomain(context.Context, openapi.PutDomainRequestObject) (openapi.PutDomainResponseObject, error) {
	return nil, errNotImplemented
}

// RotateDomainDkim is not implemented.
func (Unimplemented) RotateDomainDkim(context.Context, openapi.RotateDomainDkimRequestObject) (openapi.RotateDomainDkimResponseObject, error) {
	return nil, errNotImplemented
}

// VerifyDomain is not implemented.
func (Unimplemented) VerifyDomain(context.Context, openapi.VerifyDomainRequestObject) (openapi.VerifyDomainResponseObject, error) {
	return nil, errNotImplemented
}

// ListEmails is not implemented.
func (Unimplemented) ListEmails(context.Context, openapi.ListEmailsRequestObject) (openapi.ListEmailsResponseObject, error) {
	return nil, errNotImplemented
}

// SendEmail is not implemented.
func (Unimplemented) SendEmail(context.Context, openapi.SendEmailRequestObject) (openapi.SendEmailResponseObject, error) {
	return nil, errNotImplemented
}

// SendTemplateEmail is not implemented.
func (Unimplemented) SendTemplateEmail(context.Context, openapi.SendTemplateEmailRequestObject) (openapi.SendTemplateEmailResponseObject, error) {
	return nil, errNotImplemented
}

// GetEmail is not implemented.
func (Unimplemented) GetEmail(context.Context, openapi.GetEmailRequestObject) (openapi.GetEmailResponseObject, error) {
	return nil, errNotImplemented
}

// CancelEmail is not implemented.
func (Unimplemented) CancelEmail(context.Context, openapi.CancelEmailRequestObject) (openapi.CancelEmailResponseObject, error) {
	return nil, errNotImplemented
}

// ListEmailEvents is not implemented.
func (Unimplemented) ListEmailEvents(context.Context, openapi.ListEmailEventsRequestObject) (openapi.ListEmailEventsResponseObject, error) {
	return nil, errNotImplemented
}

// ListRelays is not implemented.
func (Unimplemented) ListRelays(context.Context, openapi.ListRelaysRequestObject) (openapi.ListRelaysResponseObject, error) {
	return nil, errNotImplemented
}

// DeleteRelay is not implemented.
func (Unimplemented) DeleteRelay(context.Context, openapi.DeleteRelayRequestObject) (openapi.DeleteRelayResponseObject, error) {
	return nil, errNotImplemented
}

// GetRelay is not implemented.
func (Unimplemented) GetRelay(context.Context, openapi.GetRelayRequestObject) (openapi.GetRelayResponseObject, error) {
	return nil, errNotImplemented
}

// PutRelay is not implemented.
func (Unimplemented) PutRelay(context.Context, openapi.PutRelayRequestObject) (openapi.PutRelayResponseObject, error) {
	return nil, errNotImplemented
}

// ListSuppressions is not implemented.
func (Unimplemented) ListSuppressions(context.Context, openapi.ListSuppressionsRequestObject) (openapi.ListSuppressionsResponseObject, error) {
	return nil, errNotImplemented
}

// CreateSuppression is not implemented.
func (Unimplemented) CreateSuppression(context.Context, openapi.CreateSuppressionRequestObject) (openapi.CreateSuppressionResponseObject, error) {
	return nil, errNotImplemented
}

// DeleteSuppression is not implemented.
func (Unimplemented) DeleteSuppression(context.Context, openapi.DeleteSuppressionRequestObject) (openapi.DeleteSuppressionResponseObject, error) {
	return nil, errNotImplemented
}

// ListTemplates is not implemented.
func (Unimplemented) ListTemplates(context.Context, openapi.ListTemplatesRequestObject) (openapi.ListTemplatesResponseObject, error) {
	return nil, errNotImplemented
}

// DeleteTemplate is not implemented.
func (Unimplemented) DeleteTemplate(context.Context, openapi.DeleteTemplateRequestObject) (openapi.DeleteTemplateResponseObject, error) {
	return nil, errNotImplemented
}

// GetTemplate is not implemented.
func (Unimplemented) GetTemplate(context.Context, openapi.GetTemplateRequestObject) (openapi.GetTemplateResponseObject, error) {
	return nil, errNotImplemented
}

// PutTemplate is not implemented.
func (Unimplemented) PutTemplate(context.Context, openapi.PutTemplateRequestObject) (openapi.PutTemplateResponseObject, error) {
	return nil, errNotImplemented
}

// PreviewTemplate is not implemented.
func (Unimplemented) PreviewTemplate(context.Context, openapi.PreviewTemplateRequestObject) (openapi.PreviewTemplateResponseObject, error) {
	return nil, errNotImplemented
}

// GetTemplateVersion is not implemented.
func (Unimplemented) GetTemplateVersion(context.Context, openapi.GetTemplateVersionRequestObject) (openapi.GetTemplateVersionResponseObject, error) {
	return nil, errNotImplemented
}

// ListWebhooks is not implemented.
func (Unimplemented) ListWebhooks(context.Context, openapi.ListWebhooksRequestObject) (openapi.ListWebhooksResponseObject, error) {
	return nil, errNotImplemented
}

// DeleteWebhook is not implemented.
func (Unimplemented) DeleteWebhook(context.Context, openapi.DeleteWebhookRequestObject) (openapi.DeleteWebhookResponseObject, error) {
	return nil, errNotImplemented
}

// GetWebhook is not implemented.
func (Unimplemented) GetWebhook(context.Context, openapi.GetWebhookRequestObject) (openapi.GetWebhookResponseObject, error) {
	return nil, errNotImplemented
}

// PutWebhook is not implemented.
func (Unimplemented) PutWebhook(context.Context, openapi.PutWebhookRequestObject) (openapi.PutWebhookResponseObject, error) {
	return nil, errNotImplemented
}

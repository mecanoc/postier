package v1alpha1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// ConditionReady is true once Postier runs with the last version of the resource.
const ConditionReady = "Ready"

// SecretKeyRef points to one key of a Secret of the same namespace.
type SecretKeyRef struct {
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// +kubebuilder:validation:MinLength=1
	Key string `json:"key"`
}

// Status is common to every resource.
type Status struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// SendingDomainSpec is a domain Postier can send from.
// +kubebuilder:validation:XValidation:rule="(self.transport == 'relay') == has(self.relay)",message="relay is required with the transport relay, and only then"
type SendingDomainSpec struct {
	// Domain name, such as example.com.
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^([a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?\.)+[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="domain cannot change"
	Domain string `json:"domain"`
	// direct delivers to the mail servers of the recipients and tracks bounces. relay hands over to a relay.
	// +kubebuilder:validation:Enum=direct;relay
	Transport string `json:"transport"`
	// Name of an SMTPRelay of the same namespace.
	// +optional
	Relay string `json:"relay,omitempty"`
	// Host of the bounce addresses. Defaults to bounces.<domain>.
	// +optional
	ReturnPathHost string `json:"returnPathHost,omitempty"`
}

// DNSRecord is a record to publish.
type DNSRecord struct {
	// +kubebuilder:validation:Enum=dkim;spf;dmarc;returnPath
	Purpose string `json:"purpose"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Value   string `json:"value"`
	// +kubebuilder:validation:Enum=pending;valid;invalid
	State string `json:"state"`
}

// SendingDomainStatus tells which records to publish.
type SendingDomainStatus struct {
	Status `json:",inline"`
	// +optional
	Verified bool `json:"verified,omitempty"`
	// +optional
	DNSRecords []DNSRecord `json:"dnsRecords,omitempty"`
}

// SendingDomain is a domain Postier can send from.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=postier
// +kubebuilder:printcolumn:name="Domain",type=string,JSONPath=`.spec.domain`
// +kubebuilder:printcolumn:name="Transport",type=string,JSONPath=`.spec.transport`
// +kubebuilder:printcolumn:name="Verified",type=boolean,JSONPath=`.status.verified`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
type SendingDomain struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SendingDomainSpec   `json:"spec"`
	Status SendingDomainStatus `json:"status,omitempty"`
}

// SendingDomainList is a list of SendingDomain.
// +kubebuilder:object:root=true
type SendingDomainList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SendingDomain `json:"items"`
}

// SMTPRelaySpec is an SMTP server that accepts the emails of Postier.
// +kubebuilder:validation:XValidation:rule="has(self.username) == has(self.passwordSecretRef)",message="username and passwordSecretRef go together"
// +kubebuilder:validation:XValidation:rule="self.tls != 'none' || !has(self.username)",message="credentials need TLS"
type SMTPRelaySpec struct {
	// +kubebuilder:validation:MinLength=1
	Host string `json:"host"`
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port int32 `json:"port"`
	// +kubebuilder:validation:Enum=starttls;implicit;none
	// +kubebuilder:default=starttls
	// +optional
	TLS string `json:"tls,omitempty"`
	// +optional
	Username string `json:"username,omitempty"`
	// +optional
	PasswordSecretRef *SecretKeyRef `json:"passwordSecretRef,omitempty"`
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	// +kubebuilder:default=5
	// +optional
	MaxConnections int32 `json:"maxConnections,omitempty"`
}

// SMTPRelay is an SMTP server that accepts the emails of Postier.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=postier
// +kubebuilder:printcolumn:name="Host",type=string,JSONPath=`.spec.host`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
type SMTPRelay struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SMTPRelaySpec `json:"spec"`
	Status Status        `json:"status,omitempty"`
}

// SMTPRelayList is a list of SMTPRelay.
// +kubebuilder:object:root=true
type SMTPRelayList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SMTPRelay `json:"items"`
}

// TemplateContent is the content of a template in one locale.
// +kubebuilder:validation:XValidation:rule="has(self.html) || has(self.text)",message="html or text is required"
type TemplateContent struct {
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=998
	Subject string `json:"subject"`
	// +optional
	HTML string `json:"html,omitempty"`
	// +optional
	Text string `json:"text,omitempty"`
}

// EmailTemplateSpec is a template. A change adds a version.
// +kubebuilder:validation:XValidation:rule="self.defaultLocale in self.contents",message="contents needs the default locale"
type EmailTemplateSpec struct {
	// +kubebuilder:validation:MaxLength=1000
	// +optional
	Description string `json:"description,omitempty"`
	// +kubebuilder:validation:Pattern=`^[a-z]{2,3}(-[A-Z]{2})?$`
	DefaultLocale string `json:"defaultLocale"`
	// One content per locale.
	// +kubebuilder:validation:MinProperties=1
	// +kubebuilder:validation:MaxProperties=100
	Contents map[string]TemplateContent `json:"contents"`
	// +optional
	RequiredVariables []string `json:"requiredVariables,omitempty"`
}

// EmailTemplateStatus tells which version is the latest.
type EmailTemplateStatus struct {
	Status `json:",inline"`
	// +optional
	Version int64 `json:"version,omitempty"`
}

// EmailTemplate is a versioned template.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=postier
// +kubebuilder:printcolumn:name="Version",type=integer,JSONPath=`.status.version`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
type EmailTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   EmailTemplateSpec   `json:"spec"`
	Status EmailTemplateStatus `json:"status,omitempty"`
}

// EmailTemplateList is a list of EmailTemplate.
// +kubebuilder:object:root=true
type EmailTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []EmailTemplate `json:"items"`
}

// EventType is a type of event of the HTTP API.
// +kubebuilder:validation:Enum=email.queued;email.canceled;recipient.deferred;recipient.delivered;recipient.relayed;recipient.bounced;recipient.failed;recipient.suppressed;recipient.complained
type EventType string

// WebhookEndpointSpec is a URL that receives events.
type WebhookEndpointSpec struct {
	// +kubebuilder:validation:Pattern=`^https?://`
	URL string `json:"url"`
	// +kubebuilder:validation:MinItems=1
	Events []EventType `json:"events"`
	// Signing secret, in the format of Standard Webhooks (whsec_...).
	SecretRef SecretKeyRef `json:"secretRef"`
	// Stops the notifications without deleting the resource.
	// +optional
	Suspend bool `json:"suspend,omitempty"`
}

// WebhookEndpoint is a URL that receives events.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=postier
// +kubebuilder:printcolumn:name="URL",type=string,JSONPath=`.spec.url`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
type WebhookEndpoint struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   WebhookEndpointSpec `json:"spec"`
	Status Status              `json:"status,omitempty"`
}

// WebhookEndpointList is a list of WebhookEndpoint.
// +kubebuilder:object:root=true
type WebhookEndpointList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []WebhookEndpoint `json:"items"`
}

// APIKeySpec is an API key. Its value is written to a Secret.
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="an API key cannot change: create another one"
type APIKeySpec struct {
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:items:Enum=send;read;admin
	Scopes []string `json:"scopes"`
	// +kubebuilder:validation:Enum=live;sandbox
	// +kubebuilder:default=live
	// +optional
	Mode string `json:"mode,omitempty"`
	// Sending domains this key can use and read. All of them when empty.
	// +optional
	AllowedDomains []string `json:"allowedDomains,omitempty"`
	// Secret that receives the value, under the key "apiKey". The controller creates it.
	// +kubebuilder:validation:MinLength=1
	SecretName string `json:"secretName"`
}

// APIKeyStatus tells which key of the HTTP API this resource created.
type APIKeyStatus struct {
	Status `json:",inline"`
	// +optional
	ID string `json:"id,omitempty"`
}

// APIKey is an API key whose value is written to a Secret.
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=postier
// +kubebuilder:printcolumn:name="Mode",type=string,JSONPath=`.spec.mode`
// +kubebuilder:printcolumn:name="Secret",type=string,JSONPath=`.spec.secretName`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
type APIKey struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   APIKeySpec   `json:"spec"`
	Status APIKeyStatus `json:"status,omitempty"`
}

// APIKeyList is a list of APIKey.
// +kubebuilder:object:root=true
type APIKeyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []APIKey `json:"items"`
}

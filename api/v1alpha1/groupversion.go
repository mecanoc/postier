// Package v1alpha1 holds the custom resources that configure Postier on Kubernetes.
//
// Each resource mirrors a resource of the HTTP API: the controller writes them there.
// +kubebuilder:object:generate=true
// +groupName=postier.mecanoc.fr
package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// GroupVersion is the group and the version of these resources.
var GroupVersion = schema.GroupVersion{Group: "postier.mecanoc.fr", Version: "v1alpha1"}

// AddToScheme registers these resources in a scheme.
func AddToScheme(s *runtime.Scheme) error {
	s.AddKnownTypes(GroupVersion,
		&SendingDomain{}, &SendingDomainList{},
		&SMTPRelay{}, &SMTPRelayList{},
		&EmailTemplate{}, &EmailTemplateList{},
		&WebhookEndpoint{}, &WebhookEndpointList{},
		&APIKey{}, &APIKeyList{},
	)
	metav1.AddToGroupVersion(s, GroupVersion)
	return nil
}

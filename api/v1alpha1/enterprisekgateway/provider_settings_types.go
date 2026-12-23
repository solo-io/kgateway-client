package enterprisekgateway

import (
	upstream "github.com/kgateway-dev/kgateway/v2/api/v1alpha1/kgateway"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	gwv1 "sigs.k8s.io/gateway-api/apis/v1"
)

// ExtAuthProviderSettings configures the default ExtAuth provider for a GatewayClass.
// An EnterpriseKgatewayTrafficPolicy uses it when entExtAuth has no extensionRef.
type ExtAuthProviderSettings struct {
	// RequestTimeout is the timeout for each gRPC request. Defaults to Envoy's 200ms.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MaxLength=32
	// +kubebuilder:validation:XValidation:rule="matches(self, '^([0-9]{1,5}([.][0-9]{1,9})?(h|m|s|ms)){1,4}$')",message="invalid timeout value"
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('1ms')",message="requestTimeout must be at least 1ms."
	RequestTimeout *metav1.Duration `json:"requestTimeout,omitempty"`

	// FailOpen determines if requests are allowed when the ext auth service is unavailable.
	// Defaults to false.
	// +optional
	FailOpen *bool `json:"failOpen,omitempty"`

	// StatusOnError sets the HTTP status code returned to the client when the
	// auth server returns an error or cannot be reached. Must be a status code that Envoy defines.
	// Defaults to 403 Forbidden.
	// +optional
	// +kubebuilder:validation:Enum=100;200;201;202;203;204;205;206;207;208;226;300;301;302;303;304;305;307;308;400;401;402;403;404;405;406;407;408;409;410;411;412;413;414;415;416;417;421;422;423;424;426;428;429;431;500;501;502;503;504;505;506;507;508;510;511
	StatusOnError *int32 `json:"statusOnError,omitempty"`

	// WithRequestBody allows the request body to be buffered and sent to the auth service.
	// Warning: buffering has implications for streaming and therefore performance.
	// +optional
	WithRequestBody *upstream.ExtAuthBufferSettings `json:"withRequestBody,omitempty"`

	// ClearRouteCache determines if the route cache should be cleared to allow the
	// external authentication service to correctly affect routing decisions.
	// Defaults to false.
	// +optional
	ClearRouteCache *bool `json:"clearRouteCache,omitempty"`

	// Authority is the authority header to use for the gRPC service.
	// Defaults to the generated Envoy cluster name.
	// +optional
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[!-~]+$`
	Authority *string `json:"authority,omitempty"`

	// HeadersToForward specifies which client request headers to forward to the auth service.
	// Header names are matched case-insensitively.
	//
	// By default, all client request headers are forwarded. If set, list every header
	// that an AuthConfig used on this GatewayClass reads.
	//
	// Common examples: ["cookie", "authorization", "x-forwarded-for"]
	// See the [Envoy docs](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/http/ext_authz/v3/ext_authz.proto#envoy-v3-api-field-extensions-filters-http-ext-authz-v3-extauthz-allowed-headers).
	// +optional
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=256
	// +listType=set
	HeadersToForward []gwv1.HTTPHeaderName `json:"headersToForward,omitempty"`
}

// RateLimitProviderSettings configures the default RateLimit provider for a GatewayClass.
// An EnterpriseKgatewayTrafficPolicy uses it when entRateLimit has no extensionRef.
type RateLimitProviderSettings struct {
	// Timeout provides an optional timeout value for requests to the rate limit service.
	// Defaults to 100ms.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MaxLength=32
	// +kubebuilder:validation:XValidation:rule="matches(self, '^([0-9]{1,5}([.][0-9]{1,9})?(h|m|s|ms)){1,4}$')",message="invalid timeout value"
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('1ms')",message="timeout must be at least 1ms."
	Timeout *metav1.Duration `json:"timeout,omitempty"`

	// FailOpen determines if requests are limited when the rate limit service is unavailable.
	// Defaults to true, allowing those requests through without rate limiting.
	// +optional
	FailOpen *bool `json:"failOpen,omitempty"`

	// XRateLimitHeaders configures the standard version to use for X-RateLimit headers emitted.
	// See [envoy docs](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/http/ratelimit/v3/rate_limit.proto#envoy-v3-api-field-extensions-filters-http-ratelimit-v3-ratelimit-enable-x-ratelimit-headers) for more info.
	// Disabled by default.
	// +optional
	// +kubebuilder:validation:Enum=Off;DraftVersion03
	XRateLimitHeaders *upstream.XRateLimitHeadersStandard `json:"xRateLimitHeaders,omitempty"`

	// Authority is the authority header to use for the gRPC service.
	// Defaults to the generated Envoy cluster name.
	// +optional
	// +kubebuilder:validation:MaxLength=253
	// +kubebuilder:validation:Pattern=`^[!-~]+$`
	Authority *string `json:"authority,omitempty"`

	// PercentEnabled specifies the percentage of requests for which the global rate limit filter
	// calls the rate limit service. Requests outside this percentage skip the filter entirely.
	// Defaults to 100.
	// See the [Envoy docs](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/http/ratelimit/v3/rate_limit.proto#envoy-v3-api-field-extensions-filters-http-ratelimit-v3-ratelimit-filter-enabled).
	// +optional
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	PercentEnabled *int32 `json:"percentEnabled,omitempty"`

	// PercentEnforced specifies the percentage of checked requests for which the filter
	// enforces the rate limit decision. Defaults to 100.
	// Set PercentEnabled to 100 and PercentEnforced to 0 for shadow mode, which records
	// decisions in stats without enforcing them.
	// See the [Envoy docs](https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/http/ratelimit/v3/rate_limit.proto#envoy-v3-api-field-extensions-filters-http-ratelimit-v3-ratelimit-filter-enforced).
	// +optional
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=100
	PercentEnforced *int32 `json:"percentEnforced,omitempty"`
}

// WAFProviderSettings configures calls to the GatewayClass's default WAF server
// and to servers referenced by entWAF.wafServerRef.
type WAFProviderSettings struct {
	// MessageTimeout is the timeout for each message sent to the WAF server.
	// Must be between 1ms and 1h. Defaults to KGW_WAF_MESSAGE_TIMEOUT, or 5s if
	// the controller setting is unset.
	// +optional
	// +kubebuilder:validation:Type=string
	// +kubebuilder:validation:MaxLength=32
	// +kubebuilder:validation:XValidation:rule="matches(self, '^([0-9]{1,5}([.][0-9]{1,9})?(h|m|s|ms)){1,4}$')",message="invalid timeout value"
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('1ms')",message="messageTimeout must be at least 1ms."
	// +kubebuilder:validation:XValidation:rule="duration(self) <= duration('1h')",message="messageTimeout must be at most 1h."
	MessageTimeout *metav1.Duration `json:"messageTimeout,omitempty"`

	// FailOpen allows requests when the WAF server is unavailable or messageTimeout expires.
	// Defaults to false. WAF responses still apply, including rejections due to an invalid WAFPolicy.
	// +optional
	FailOpen *bool `json:"failOpen,omitempty"`
}

package model

import (
	"strings"
)

// Location represents where a transform reads from or writes to.
type Location string

const (
	LocationPath   Location = "path"
	LocationQuery  Location = "query"
	LocationBody   Location = "body"
	LocationHeader Location = "header"
	LocationUnknown Location = "unknown"
)

func ParseLocation(prefix string) Location {
	switch prefix {
	case "path":
		return LocationPath
	case "query":
		return LocationQuery
	case "body":
		return LocationBody
	case "header":
		return LocationHeader
	default:
		return LocationUnknown
	}
}

// Oauth2Type indicates where client credentials are placed when fetching a token.
type Oauth2Type string

const (
	Oauth2TypeHeader Oauth2Type = "HEADER"
	Oauth2TypeBody   Oauth2Type = "BODY"
)

// AuthConfig represents resolved authentication config attached to a backend.
type AuthConfig interface {
	Code() string
}

type BasicAuth struct {
	AuthCode string
	Username string
	Password string
}

func (b BasicAuth) Code() string { return b.AuthCode }

type Oauth2Auth struct {
	AuthCode     string
	URL          string
	ClientID     string
	ClientSecret string
	Scope        string
	GrantType    string
	OAuth2Type   Oauth2Type
}

func (o Oauth2Auth) Code() string { return o.AuthCode }

// BackendDefinition represents a target backend server.
type BackendDefinition struct {
	BaseURL        string
	ConnectTimeout int // milliseconds
	ReadTimeout    int // milliseconds
	Auth           AuthConfig
}

func (b *BackendDefinition) IsAuthEnabled() bool {
	return b.Auth != nil
}

// ParamTransform defines a parameter transformation rule.
// Format for From/To is "location:name".
type ParamTransform struct {
	From string
	To   string
}

func (t *ParamTransform) FromLocation() Location {
	return ParseLocation(splitPrefix(t.From))
}

func (t *ParamTransform) ToLocation() Location {
	if t.IsDrop() {
		return LocationUnknown
	}
	return ParseLocation(splitPrefix(t.To))
}

func (t *ParamTransform) FromName() string {
	return splitName(t.From)
}

func (t *ParamTransform) ToName() string {
	if t.IsDrop() {
		return ""
	}
	return splitName(t.To)
}

func (t *ParamTransform) IsDrop() bool {
	return t.To == ""
}

func (t *ParamTransform) TouchesBody() bool {
	return t.FromLocation() == LocationBody || (!t.IsDrop() && t.ToLocation() == LocationBody)
}

func splitPrefix(val string) string {
	idx := strings.IndexByte(val, ':')
	if idx < 0 {
		return val
	}
	return val[:idx]
}

func splitName(val string) string {
	idx := strings.IndexByte(val, ':')
	if idx < 0 {
		return ""
	}
	return val[idx+1:]
}

// RouteDefinition defines a single proxy route.
type RouteDefinition struct {
	ID         string
	Source     string
	Target     string
	Backend    string
	Methods    []string
	Transforms []ParamTransform
	Produces   string
}

func (r *RouteDefinition) RequiredQueryParams() []string {
	var params []string
	for _, t := range r.Transforms {
		if t.FromLocation() == LocationQuery {
			params = append(params, t.FromName())
		}
	}
	return params
}

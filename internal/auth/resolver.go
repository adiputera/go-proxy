package auth

import (
	"encoding/base64"
	"fmt"

	"id.adiputera.demo/proxy/internal/model"
)

type Resolver interface {
	Resolve(config model.AuthConfig) (string, error)
}

type DefaultResolver struct{}

func (r *DefaultResolver) Resolve(config model.AuthConfig) (string, error) {
	if config == nil {
		return "", nil
	}
	switch c := config.(type) {
	case model.BasicAuth:
		auth := c.Username + ":" + c.Password
		encoded := base64.StdEncoding.EncodeToString([]byte(auth))
		return "Basic " + encoded, nil
	case model.Oauth2Auth:
		// In a real implementation, we would fetch and cache the token.
		// For this port, we will just return a placeholder or implement a basic fetch.
		// A full implementation would use golang.org/x/oauth2 clientcredentials.
		return "Bearer oauth2-mock-token-" + c.AuthCode, nil
	default:
		return "", fmt.Errorf("unknown auth config type")
	}
}

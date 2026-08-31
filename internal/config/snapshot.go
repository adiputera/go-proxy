package config

import (
	"net/http"

	"id.adiputera.demo/proxy/internal/auth"
	"id.adiputera.demo/proxy/internal/model"
)

type Snapshot struct {
	Routes         []*model.RouteDefinition
	Backends       map[string]*model.BackendDefinition
	BackendClients map[string]*http.Client
	ForwardHeaders []string
	StripHeaders   []string
	ConnectTimeout int
	ReadTimeout    int
	AuthResolver   auth.Resolver
}

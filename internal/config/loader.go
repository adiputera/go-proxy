package config

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"id.adiputera.demo/proxy/internal/auth"
	"id.adiputera.demo/proxy/internal/model"
	"id.adiputera.demo/proxy/internal/persistence"
	"id.adiputera.demo/proxy/internal/routing"
)

type Loader struct {
	db *pgxpool.Pool
	q  *persistence.Queries
}

func NewLoader(db *pgxpool.Pool) *Loader {
	return &Loader{
		db: db,
		q:  persistence.New(db),
	}
}

func (l *Loader) Load(ctx context.Context) (*Snapshot, error) {
	globals, err := l.q.GetGlobals(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load globals: %w", err)
	}

	backendRows, err := l.q.GetBackendsWithAuth(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load backends: %w", err)
	}

	backends := make(map[string]*model.BackendDefinition)
	for _, r := range backendRows {
		b := &model.BackendDefinition{
			BaseURL:        r.BaseUrl,
			ConnectTimeout: int(r.ConnectTimeoutMs.Int32),
			ReadTimeout:    int(r.ReadTimeoutMs.Int32),
		}

		if r.AuthCode.Valid {
			if r.AuthType.String == "BASIC" {
				b.Auth = model.BasicAuth{
					AuthCode: r.AuthCode.String,
					Username: r.Username.String,
					Password: r.Password.String,
				}
			} else if r.AuthType.String == "OAUTH2" {
				b.Auth = model.Oauth2Auth{
					AuthCode:     r.AuthCode.String,
					URL:          r.Url.String,
					ClientID:     r.ClientID.String,
					ClientSecret: r.ClientSecret.String,
					Scope:        r.Scope.String,
					GrantType:    r.GrantType.String,
					OAuth2Type:   model.Oauth2Type(r.Oauth2Type.String),
				}
			}
		}
		backends[r.ID] = b
	}

	routeRows, err := l.q.GetRoutes(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load routes: %w", err)
	}

	transformRows, err := l.q.GetRouteTransforms(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load transforms: %w", err)
	}

	transformsByRoute := make(map[string][]model.ParamTransform)
	for _, tr := range transformRows {
		t := model.ParamTransform{
			From: tr.FromRef,
			To:   tr.ToRef.String,
		}
		transformsByRoute[tr.RouteID] = append(transformsByRoute[tr.RouteID], t)
	}

	var routes []*model.RouteDefinition
	for _, r := range routeRows {
		route := &model.RouteDefinition{
			ID:         r.ID,
			Source:     r.Source,
			Target:     r.Target,
			Backend:    r.BackendID,
			Methods:    r.Methods,
			Produces:   r.Produces.String,
			Transforms: transformsByRoute[r.ID],
		}
		routes = append(routes, route)
	}

	routing.Compile(routes)

	clients := make(map[string]*http.Client)
	for id, b := range backends {
		ct := b.ConnectTimeout
		if ct == 0 {
			ct = int(globals.ConnectTimeoutMs)
		}
		rt := b.ReadTimeout
		if rt == 0 {
			rt = int(globals.ReadTimeoutMs)
		}

		// Simplified client setup. In reality, you'd use custom Transport for ConnectTimeout.
		client := &http.Client{
			Timeout: time.Duration(rt) * time.Millisecond,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		clients[id] = client
	}

	return &Snapshot{
		Routes:         routes,
		Backends:       backends,
		BackendClients: clients,
		ForwardHeaders: globals.ForwardHeaders,
		StripHeaders:   globals.StripHeaders,
		ConnectTimeout: int(globals.ConnectTimeoutMs),
		ReadTimeout:    int(globals.ReadTimeoutMs),
		AuthResolver:   &auth.DefaultResolver{},
	}, nil
}

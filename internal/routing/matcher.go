package routing

import (
	"net/http"
	"strings"

	"id.adiputera.demo/proxy/internal/model"
)

// MatchResult holds the successful match outcome.
type MatchResult struct {
	Route         *model.RouteDefinition
	PathVariables map[string]string
}

// Match attempts to match an incoming request against a list of routes.
// The routes are expected to be pre-sorted by specificity if needed.
func Match(req *http.Request, routes []*model.RouteDefinition) *MatchResult {
	method := req.Method
	path := req.URL.Path
	query := req.URL.Query()

	pathSegments := strings.Split(strings.TrimPrefix(path, "/"), "/")

	for _, route := range routes {
		// 1. Check Method
		if len(route.Methods) > 0 {
			methodMatch := false
			for _, rm := range route.Methods {
				if strings.EqualFold(rm, method) {
					methodMatch = true
					break
				}
			}
			if !methodMatch {
				continue
			}
		}

		// 2. Check Path Pattern
		patternSegments := strings.Split(strings.TrimPrefix(route.Source, "/"), "/")
		if len(pathSegments) != len(patternSegments) {
			// Basic support for Exact length match. 
			// (Java Spring PathPattern handles trailing slashes differently, but we do strict match here)
			// Wait, Spring handles /** differently (suffix match). 
			// Let's implement trailing /** support if the last pattern segment is "**".
			isCatchAll := false
			if len(patternSegments) > 0 && patternSegments[len(patternSegments)-1] == "**" {
				if len(pathSegments) >= len(patternSegments)-1 {
					isCatchAll = true
				}
			}
			if !isCatchAll {
				continue
			}
		}

		pathVars := make(map[string]string)
		pathMatch := true

		for i, pSeg := range patternSegments {
			if pSeg == "**" && i == len(patternSegments)-1 {
				// Catch all remaining segments
				break
			}
			reqSeg := pathSegments[i]

			if strings.HasPrefix(pSeg, "{") && strings.HasSuffix(pSeg, "}") {
				varName := pSeg[1 : len(pSeg)-1]
				pathVars[varName] = reqSeg
			} else if !strings.EqualFold(pSeg, reqSeg) {
				pathMatch = false
				break
			}
		}

		if !pathMatch {
			continue
		}

		// 3. Check Required Query Params
		requiredParams := route.RequiredQueryParams()
		queryMatch := true
		for _, param := range requiredParams {
			if !query.Has(param) {
				queryMatch = false
				break
			}
		}

		if !queryMatch {
			continue
		}

		return &MatchResult{
			Route:         route,
			PathVariables: pathVars,
		}
	}

	return nil
}

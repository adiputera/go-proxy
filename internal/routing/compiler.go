package routing

import (
	"sort"
	"strings"

	"id.adiputera.demo/proxy/internal/model"
)

// Compile pre-sorts routes so that more specific routes are matched first.
// It prioritizes routes with required query parameters (from transforms) and
// longer path patterns.
func Compile(routes []*model.RouteDefinition) {
	sort.SliceStable(routes, func(i, j int) bool {
		r1 := routes[i]
		r2 := routes[j]

		// 1. Routes with required query parameters have higher priority
		q1 := len(r1.RequiredQueryParams())
		q2 := len(r2.RequiredQueryParams())
		if q1 != q2 {
			return q1 > q2
		}

		// 2. Specificity of Path: more segments -> higher priority
		p1Segments := strings.Split(r1.Source, "/")
		p2Segments := strings.Split(r2.Source, "/")
		if len(p1Segments) != len(p2Segments) {
			return len(p1Segments) > len(p2Segments)
		}

		// 3. Fallback to ID lexicographically to ensure stability
		return r1.ID < r2.ID
	})
}

package transform

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"id.adiputera.demo/proxy/internal/model"
)

// Orchestrator Result
type Result struct {
	TargetURI          string
	ForwardBody        []byte
	ForwardContentType string
	ForwardHeaders     http.Header
}

// Apply runs the transform pipeline for one request.
func Apply(
	route *model.RouteDefinition,
	matchedPathVars map[string]string,
	rawQueryParams url.Values,
	requestBody []byte,
	requestContentType string,
	inboundHeaders http.Header,
	backendBaseURL string,
) (*Result, error) {

	hasBodyTransforms := false
	for _, t := range route.Transforms {
		if t.TouchesBody() {
			hasBodyTransforms = true
			break
		}
	}

	var doc any
	if hasBodyTransforms && len(requestBody) > 0 {
		// Only supporting JSON for now in the Go port
		if err := json.Unmarshal(requestBody, &doc); err != nil {
			return nil, fmt.Errorf("failed to parse request body: %w", err)
		}
	}

	workPath := make(map[string]string)
	for k, v := range matchedPathVars {
		workPath[k] = v
	}

	workQuery := flatten(rawQueryParams)
	outPath := make(map[string]string)
	for k, v := range workPath {
		outPath[k] = v
	}
	outQuery := make(map[string]string)

	workHeaders := make(http.Header)
	for k, v := range inboundHeaders {
		workHeaders[k] = v
	}
	outHeaders := make(http.Header)

	for _, t := range route.Transforms {
		doc = applyOne(route, t, workPath, workQuery, outPath, outQuery, workHeaders, outHeaders, doc)
	}

	// Copy remaining unmutated queries
	for k, v := range workQuery {
		if _, exists := outQuery[k]; !exists {
			outQuery[k] = v
		}
	}

	// Copy remaining unmutated headers
	for k, v := range workHeaders {
		if _, exists := outHeaders[k]; !exists {
			outHeaders[k] = v
		}
	}

	var forwardBody []byte
	var forwardContentType string
	var err error

	if hasBodyTransforms {
		forwardBody, err = json.Marshal(doc)
		if err != nil {
			return nil, fmt.Errorf("failed to serialize body: %w", err)
		}
		forwardContentType = "application/json"
	} else {
		forwardBody = requestBody
		forwardContentType = requestContentType
	}

	targetURI := buildTargetURL(backendBaseURL, route.Target, outPath, outQuery)

	return &Result{
		TargetURI:          targetURI,
		ForwardBody:        forwardBody,
		ForwardContentType: forwardContentType,
		ForwardHeaders:     outHeaders,
	}, nil
}

func applyOne(
	route *model.RouteDefinition,
	t model.ParamTransform,
	workPath, workQuery, outPath, outQuery map[string]string,
	workHeaders, outHeaders http.Header,
	doc any,
) any {
	from := t.FromLocation()
	to := t.ToLocation()
	fromName := t.FromName()
	toName := t.ToName()

	if t.IsDrop() {
		if from == model.LocationBody {
			return removeAt(doc, normalizePointer(fromName))
		}
		if from == model.LocationHeader {
			workHeaders.Del(fromName)
			return doc
		}
		return doc // other drops not supported
	}

	switch from {
	case model.LocationQuery:
		v, exists := workQuery[fromName]
		if !exists {
			break
		}
		delete(workQuery, fromName)
		switch to {
		case model.LocationPath:
			outPath[toName] = v
		case model.LocationQuery:
			outQuery[toName] = v
		case model.LocationBody:
			doc = setAt(doc, normalizePointer(toName), v)
		case model.LocationHeader:
			outHeaders.Add(toName, v)
		}

	case model.LocationPath:
		v, exists := workPath[fromName]
		if !exists {
			break
		}
		switch to {
		case model.LocationPath:
			outPath[toName] = v
			if fromName != toName {
				delete(outPath, fromName)
			}
		case model.LocationQuery:
			outQuery[toName] = v
			delete(outPath, fromName)
		case model.LocationBody:
			doc = setAt(doc, normalizePointer(toName), v)
			delete(outPath, fromName)
		case model.LocationHeader:
			outHeaders.Add(toName, v)
			delete(outPath, fromName)
		}

	case model.LocationBody:
		v := readAt(doc, normalizePointer(fromName))
		doc = removeAt(doc, normalizePointer(fromName))
		if v == nil {
			break
		}
		strVal := fmt.Sprintf("%v", v)
		switch to {
		case model.LocationPath:
			outPath[toName] = strVal
		case model.LocationQuery:
			outQuery[toName] = strVal
		case model.LocationBody:
			doc = setAt(doc, normalizePointer(toName), v)
		case model.LocationHeader:
			outHeaders.Add(toName, strVal)
		}

	case model.LocationHeader:
		switch to {
		case model.LocationPath:
			v := workHeaders.Get(fromName)
			if v != "" {
				workHeaders.Del(fromName)
				outPath[toName] = v
			}
		case model.LocationQuery:
			v := workHeaders.Get(fromName)
			if v != "" {
				workHeaders.Del(fromName)
				outQuery[toName] = v
			}
		case model.LocationBody:
			v := workHeaders.Get(fromName)
			if v != "" {
				workHeaders.Del(fromName)
				doc = setAt(doc, normalizePointer(toName), v)
			}
		case model.LocationHeader:
			if strings.EqualFold(fromName, toName) {
				break
			}
			values := workHeaders.Values(fromName)
			if len(values) > 0 {
				workHeaders.Del(fromName)
				for _, val := range values {
					outHeaders.Add(toName, val)
				}
			}
		}
	}

	return doc
}

func flatten(raw url.Values) map[string]string {
	flat := make(map[string]string)
	for k, v := range raw {
		if len(v) > 0 {
			flat[k] = v[0]
		}
	}
	return flat
}

func normalizePointer(raw string) string {
	if raw == "" || raw == "/" {
		return ""
	}
	if !strings.HasPrefix(raw, "/") {
		return "/" + raw
	}
	return raw
}

func buildTargetURL(base, target string, pathVars map[string]string, queryVars map[string]string) string {
	// Simple replacement of {code} with the variable value
	res := base + target
	for k, v := range pathVars {
		res = strings.ReplaceAll(res, "{"+k+"}", url.PathEscape(v))
	}
	if len(queryVars) > 0 {
		q := url.Values{}
		for k, v := range queryVars {
			q.Set(k, v)
		}
		if strings.Contains(res, "?") {
			res += "&" + q.Encode()
		} else {
			res += "?" + q.Encode()
		}
	}
	return res
}

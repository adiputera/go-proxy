package transform

import (
	"strconv"
	"strings"
)

// A simplistic RFC 6901 pointer implementation over standard map[string]any.

func setAt(doc any, ptr string, value any) any {
	if ptr == "" {
		return value
	}
	segments := parsePointer(ptr)
	if doc == nil {
		doc = make(map[string]any)
	}
	writeInto(&doc, segments, value)
	return doc
}

func readAt(doc any, ptr string) any {
	if ptr == "" {
		return doc
	}
	segments := parsePointer(ptr)
	return getChild(doc, segments)
}

func removeAt(doc any, ptr string) any {
	if ptr == "" {
		return make(map[string]any)
	}
	if doc == nil {
		return nil
	}
	segments := parsePointer(ptr)
	removeInto(&doc, segments)
	return doc
}

func parsePointer(ptr string) []string {
	if !strings.HasPrefix(ptr, "/") {
		return nil
	}
	parts := strings.Split(ptr[1:], "/")
	for i, p := range parts {
		p = strings.ReplaceAll(p, "~1", "/")
		p = strings.ReplaceAll(p, "~0", "~")
		parts[i] = p
	}
	return parts
}

func writeInto(parent *any, segments []string, value any) {
	if len(segments) == 0 {
		*parent = value
		return
	}
	seg := segments[0]
	tail := segments[1:]

	if len(tail) == 0 {
		setChild(parent, seg, value)
		return
	}

	child := getChild(*parent, []string{seg})
	if child == nil {
		nextIsArr := isArrayIndex(tail[0])
		if nextIsArr {
			child = make([]any, 0)
		} else {
			child = make(map[string]any)
		}
	}

	writeInto(&child, tail, value)
	setChild(parent, seg, child)
}

func getChild(parent any, segments []string) any {
	if len(segments) == 0 {
		return parent
	}
	seg := segments[0]
	var child any
	switch p := parent.(type) {
	case map[string]any:
		child = p[seg]
	case []any:
		idx, err := strconv.Atoi(seg)
		if err == nil && idx >= 0 && idx < len(p) {
			child = p[idx]
		}
	}
	if len(segments) == 1 {
		return child
	}
	if child == nil {
		return nil
	}
	return getChild(child, segments[1:])
}

func setChild(parent *any, seg string, value any) {
	switch p := (*parent).(type) {
	case map[string]any:
		p[seg] = value
		*parent = p
	case []any:
		idx, err := strconv.Atoi(seg)
		if err == nil && idx >= 0 {
			for len(p) <= idx {
				p = append(p, nil)
			}
			p[idx] = value
			*parent = p
		}
	default:
		// Convert to object if type mismatch
		m := make(map[string]any)
		m[seg] = value
		*parent = m
	}
}

func removeInto(parent *any, segments []string) {
	if len(segments) == 0 {
		return
	}
	seg := segments[0]
	if len(segments) == 1 {
		switch p := (*parent).(type) {
		case map[string]any:
			delete(p, seg)
		case []any:
			idx, err := strconv.Atoi(seg)
			if err == nil && idx >= 0 && idx < len(p) {
				// We don't shrink the array to perfectly match Jackson, just set to nil or ignore
				// For exact Jackson parity, ArrayNode.remove shifts elements.
				p = append(p[:idx], p[idx+1:]...)
				*parent = p
			}
		}
		return
	}
	child := getChild(*parent, []string{seg})
	if child != nil {
		removeInto(&child, segments[1:])
		setChild(parent, seg, child)
	}
}

func isArrayIndex(seg string) bool {
	if seg == "" {
		return false
	}
	for _, c := range seg {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

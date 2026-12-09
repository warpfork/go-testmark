package tmtest_test

// Stand-ins for the tools the user journeys exercise.  Deliberately tiny.

import (
	"fmt"
	"strings"
)

func shout(s string) string {
	return strings.ToUpper(s)
}

// A schema is a list of required keys, one per line.
type schema []string

func compileSchema(src string) (schema, error) {
	var keys schema
	for i, line := range strings.Split(strings.TrimSuffix(src, "\n"), "\n") {
		if strings.ContainsAny(line, " \t") {
			return nil, fmt.Errorf("line %d: key %q contains a space", i+1, line)
		}
		keys = append(keys, line)
	}
	return keys, nil
}

func describeCompile(s schema, err error) string {
	if err != nil {
		return "error: " + err.Error()
	}
	return fmt.Sprintf("ok: %d keys", len(s))
}

type unification struct {
	have, lack []string
}

func unify(s schema, doc string) unification {
	present := map[string]bool{}
	for _, line := range strings.Split(doc, "\n") {
		if k, _, ok := strings.Cut(line, "="); ok {
			present[k] = true
		}
	}
	var u unification
	for _, k := range s {
		if present[k] {
			u.have = append(u.have, k)
		} else {
			u.lack = append(u.lack, k)
		}
	}
	return u
}

func showResult(u unification) string {
	lack := "none"
	if len(u.lack) > 0 {
		lack = strings.Join(u.lack, ", ")
	}
	return "have: " + strings.Join(u.have, ", ") + "\nlack: " + lack
}

func showTrace(u unification) string {
	var sb strings.Builder
	for _, k := range u.have {
		fmt.Fprintf(&sb, "require %s: present\n", k)
	}
	for _, k := range u.lack {
		fmt.Fprintf(&sb, "require %s: missing\n", k)
	}
	return sb.String()
}

// tokenize splits on whitespace, one token per line; a "!" is rejected.
func tokenize(doc string) (string, error) {
	if i := strings.IndexByte(doc, '!'); i >= 0 {
		return "", fmt.Errorf("tokenize: %q at offset %d", "!", i)
	}
	return strings.Join(strings.Fields(doc), "\n"), nil
}

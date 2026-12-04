package apigateway

import (
	"os"
	"path/filepath"
	"strings"
)

// Secrets loads credential material from Docker-style secret files and env overrides.
type Secrets struct {
	Dir string
}

func (s Secrets) read(name string, envKeys ...string) string {
	for _, key := range envKeys {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
		if path := strings.TrimSpace(os.Getenv(key + "_FILE")); path != "" {
			if b, err := os.ReadFile(path); err == nil {
				return strings.TrimSpace(string(b))
			}
		}
	}
	if name != "" && s.Dir != "" {
		if b, err := os.ReadFile(filepath.Join(s.Dir, name)); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
}

// ByName reads a secret file or env override for an inventory secret name.
func (s Secrets) ByName(secretName string) string {
	if strings.TrimSpace(secretName) == "" {
		return ""
	}
	upper := strings.ToUpper(strings.ReplaceAll(secretName, "-", "_"))
	return s.read(secretName, upper)
}

func (s Secrets) apiKey(secretName string) string {
	upper := strings.ToUpper(strings.ReplaceAll(secretName, "-", "_"))
	keys := []string{upper + "_KEY", upper}
	if strings.HasSuffix(upper, "_API") {
		prefix := strings.TrimSuffix(upper, "_API")
		keys = append(keys, prefix+"_API_KEY")
	}
	return s.read(secretName, keys...)
}

// Token reads integration-style secret files and env (e.g. yamtrack_integration_token).
func (s Secrets) Token(name string) string {
	upper := strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
	return s.read(name, upper+"_TOKEN", "YAMTRACK_TOKEN", "YAMTRACK_INTEGRATION_TOKEN")
}

func (s Secrets) token(name string) string {
	return s.Token(name)
}

func (s Secrets) qbCredentials() (user, pass string) {
	user = s.read("qb_username", "QB_USERNAME")
	pass = s.read("qb_password", "QB_PASSWORD")
	if user != "" && pass != "" {
		return user, pass
	}
	combined := s.read("qb_webui", "QB_WEBUI")
	if combined == "" {
		return "", ""
	}
	if i := strings.IndexByte(combined, ':'); i >= 0 {
		return combined[:i], combined[i+1:]
	}
	lines := strings.Split(combined, "\n")
	if len(lines) >= 2 {
		return strings.TrimSpace(lines[0]), strings.TrimSpace(lines[1])
	}
	return combined, ""
}
package settings

import (
	"fmt"
	"os"
	"strings"

	"github.com/drycc/workflow-cli/pkg/i18n"
)

// NormalizeControllerURL returns the controller URL with the HTTPS scheme.
// Scheme-less URLs default to HTTPS. Explicit http:// URLs are upgraded to
// HTTPS and report upgraded as true. Other schemes are returned unchanged.
func NormalizeControllerURL(raw string) (string, bool) {
	raw = strings.TrimSpace(raw)
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "https://"):
		return raw, false
	case strings.HasPrefix(lower, "http://"):
		return "https://" + raw[len("http://"):], true
	case strings.Contains(raw, "://"):
		return raw, false
	default:
		return "https://" + raw, false
	}
}

func normalizeControllerURLWithWarning(raw string) string {
	normalized, upgraded := NormalizeControllerURL(raw)
	if upgraded {
		fmt.Fprintf(os.Stderr, i18n.T("!    WARNING: controller URL %s uses http, which is no longer supported; using %s")+"\n", raw, normalized)
	}
	return normalized
}

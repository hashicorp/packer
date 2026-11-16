// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

package packer

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %s", err)
	}
	return string(b)
}

func TestRegisterSecret_QuotedForms(t *testing.T) {
	tests := []struct {
		name   string
		secret string
		leaks  []string
	}{
		{
			name:   "double quote",
			secret: `quote-secret"7c1d"value`,
			leaks:  []string{`quote-secret`, `7c1d`},
		},
		{
			name:   "backslash",
			secret: `bslash-secret\4e9a\value`,
			leaks:  []string{`bslash-secret`, `4e9a`},
		},
		{
			name:   "html characters",
			secret: `html-secret<5a7e>&value`,
			leaks:  []string{`html-secret`, `5a7e`},
		},
		{
			name:   "multiline with quote",
			secret: "multi-secret-\"b3f0\"\nsecond-line-secret-2d8c",
			leaks:  []string{`b3f0`, `2d8c`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			RegisterSecret(tt.secret)

			// Both the raw value and the Go-quoted form used by error
			// messages and HCL diagnostics must be redacted.
			for _, msg := range []string{
				"value: " + tt.secret,
				fmt.Sprintf("value: %q", tt.secret),
				fmt.Sprintf("with data.x.y as %q.", tt.secret),
				fmt.Sprintf("body: %s", mustJSON(t, map[string]string{"password": tt.secret})),
			} {
				got := packersdk.LogSecretFilter.FilterString(msg)
				for _, leak := range tt.leaks {
					if strings.Contains(got, leak) {
						t.Errorf("secret leaked in %q: got %q", msg, got)
					}
				}
				if !strings.Contains(got, "<sensitive>") {
					t.Errorf("expected redaction in %q: got %q", msg, got)
				}
			}
		})
	}
}

func TestRegisterSecret_PlainSecretUnchanged(t *testing.T) {
	RegisterSecret("plain-secret-6a2f")

	if got := packersdk.LogSecretFilter.FilterString(`"plain-secret-6a2f"`); got != `"<sensitive>"` {
		t.Fatalf("got %q, want %q", got, `"<sensitive>"`)
	}
}

// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

package packer

import (
	"encoding/json"
	"strconv"
	"strings"

	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

func RegisterSecret(secret string) {
	if secret == "" {
		return
	}

	secrets := map[string]struct{}{
		secret: {},
	}

	normalized := strings.ReplaceAll(secret, "\r\n", "\n")
	secrets[normalized] = struct{}{}

	for _, line := range strings.Split(normalized, "\n") {
		if line == "" {
			continue
		}
		secrets[line] = struct{}{}
	}

	// Error messages and HCL diagnostics often print values with Go's %q
	// verb, which escapes characters such as `"` and `\`, and JSON encoding
	// also escapes `<`, `>`, and `&`. Register the escaped forms as well so
	// that a quoted or JSON-encoded secret is still redacted.
	for value := range secrets {
		packersdk.LogSecretFilter.Set(value)
		if quoted := strconv.Quote(value); quoted[1:len(quoted)-1] != value {
			packersdk.LogSecretFilter.Set(quoted[1 : len(quoted)-1])
		}
		if encoded, err := json.Marshal(value); err == nil && string(encoded[1:len(encoded)-1]) != value {
			packersdk.LogSecretFilter.Set(string(encoded[1 : len(encoded)-1]))
		}
	}
}

// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

package password

import (
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"golang.org/x/crypto/bcrypt"
)

func TestConfigureDefaults(t *testing.T) {
	d, err := configureFromHCL(t, "")
	if err != nil {
		t.Fatalf("configure: %s", err)
	}
	if d.config.Length != defaultLength {
		t.Fatalf("got length %d, want %d", d.config.Length, defaultLength)
	}
	if d.config.Upper.False() || d.config.Lower.False() || d.config.Numeric.False() || d.config.Special.False() {
		t.Fatalf("expected character classes to remain enabled by default")
	}
}

func TestConfigureZeroLengthDefaults(t *testing.T) {
	d, err := configureFromHCL(t, "length = 0")
	if err != nil {
		t.Fatalf("configure: %s", err)
	}
	if d.config.Length != defaultLength {
		t.Fatalf("got length %d, want %d", d.config.Length, defaultLength)
	}
}

func TestConfigureMinimumLength(t *testing.T) {
	d, err := configureFromHCL(t, "length = 15")
	if err != nil {
		t.Fatalf("configure: %s", err)
	}
	if d.config.Length != 15 {
		t.Fatalf("got length %d, want 15", d.config.Length)
	}
}

func TestConfigureBoundaries(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"maximum length", "length = 256"},
		{"numeric only", `
upper = false
lower = false
special = false
`},
		{"ten character special pool", `
upper = false
lower = false
numeric = false
override_special = "abcdefghij"
`},
		{"override overlapping lowercase", `
upper = false
numeric = false
override_special = "abc"
`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := configureFromHCL(t, tt.src); err != nil {
				t.Fatalf("configure: %s", err)
			}
		})
	}
}

func TestConfigureExplicitFalse(t *testing.T) {
	d, err := configureFromHCL(t, `
length = 20
special = false
min_numeric = 2
min_upper = 2
`)
	if err != nil {
		t.Fatalf("configure: %s", err)
	}
	if d.config.Length != 20 {
		t.Fatalf("got length %d, want 20", d.config.Length)
	}
	if !d.config.Special.False() {
		t.Fatalf("expected special to be disabled")
	}
	if d.config.Upper.False() || d.config.Numeric.False() {
		t.Fatalf("expected unset classes to stay enabled")
	}
	if d.config.MinNumeric != 2 || d.config.MinUpper != 2 {
		t.Fatalf("got min_numeric=%d min_upper=%d", d.config.MinNumeric, d.config.MinUpper)
	}
}

func TestConfigureErrors(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		wantErr string
	}{
		{
			name:    "negative length",
			src:     "length = -1",
			wantErr: "the `length` must be at least 15",
		},
		{
			name:    "length below minimum",
			src:     "length = 14",
			wantErr: "the `length` must be at least 15",
		},
		{
			name: "all classes disabled",
			src: `
upper = false
lower = false
numeric = false
special = false
`,
			wantErr: "at least one of `upper`, `lower`, `numeric`, or `special` must be true",
		},
		{
			name: "minimum on disabled class",
			src: `
special = false
min_special = 1
`,
			wantErr: "`min_special` cannot be set when `special` is false",
		},
		{
			name: "negative minimum",
			src: `
min_upper = -1
`,
			wantErr: "`min_upper` cannot be negative",
		},
		{
			name: "minimums exceed length",
			src: `
length = 15
min_upper = 8
min_lower = 8
`,
			wantErr: "cannot exceed `length`",
		},
		{
			name: "override with special disabled",
			src: `
special = false
override_special = "!@"
`,
			wantErr: "`override_special` is set but `special` is false",
		},
		{
			name: "duplicate override characters",
			src: `
override_special = "!!"
`,
			wantErr: "duplicate",
		},
		{
			name: "double quote override",
			src: `
override_special = "!\""
`,
			wantErr: "cannot contain quotes, backslashes, or spaces",
		},
		{
			name: "backslash override",
			src: `
override_special = "!\\"
`,
			wantErr: "cannot contain quotes, backslashes, or spaces",
		},
		{
			name:    "length above maximum",
			src:     "length = 257",
			wantErr: "the `length` cannot exceed 256",
		},
		{
			name: "single character pool",
			src: `
upper = false
lower = false
numeric = false
override_special = "Q"
`,
			wantErr: "provide 1 distinct characters, but at least 10 are required",
		},
		{
			name: "nine character pool",
			src: `
upper = false
lower = false
numeric = false
override_special = "abcdefghi"
`,
			wantErr: "provide 9 distinct characters, but at least 10 are required",
		},
		{
			name: "single quote override",
			src: `
override_special = "!'"
`,
			wantErr: "cannot contain quotes, backslashes, or spaces",
		},
		{
			name: "space override",
			src: `
override_special = "! "
`,
			wantErr: "cannot contain quotes, backslashes, or spaces",
		},
		{
			name: "non-ascii override",
			src: `
override_special = "é"
`,
			wantErr: "printable ASCII",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := configureFromHCL(t, tt.src)
			if err == nil {
				t.Fatalf("expected error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestExecute(t *testing.T) {
	d, err := configureFromHCL(t, "length = 16")
	if err != nil {
		t.Fatalf("configure: %s", err)
	}

	val, err := d.Execute()
	if err != nil {
		t.Fatalf("execute: %s", err)
	}

	result := val.GetAttr("result").AsString()
	hash := val.GetAttr("bcrypt_hash").AsString()
	if len(result) != 16 {
		t.Fatalf("got result length %d, want 16", len(result))
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(result)); err != nil {
		t.Fatalf("bcrypt hash did not match generated password: %s", err)
	}
}

func configureFromHCL(t *testing.T, src string) (*Datasource, error) {
	t.Helper()

	body, diags := hclsyntax.ParseConfig([]byte(src), "test.pkr.hcl", hcl.Pos{Line: 1, Column: 1})
	if diags.HasErrors() {
		t.Fatalf("parse hcl: %s", diags)
	}

	d := &Datasource{}
	val, decodeDiags := hcldec.Decode(body.Body, d.ConfigSpec(), nil)
	if decodeDiags.HasErrors() {
		t.Fatalf("decode hcl2 spec: %s", decodeDiags)
	}

	return d, d.Configure(val)
}

func TestSensitiveOutputs(t *testing.T) {
	d := &Datasource{}
	spec := d.OutputSpec()
	for _, name := range d.SensitiveOutputs() {
		if _, ok := spec[name]; !ok {
			t.Fatalf("sensitive output %q is not in the output spec", name)
		}
	}
	want := []string{"result", "bcrypt_hash"}
	if got := d.SensitiveOutputs(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got sensitive outputs %q, want %q", got, want)
	}
}

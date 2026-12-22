// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

//go:generate packer-sdc struct-markdown
//go:generate packer-sdc mapstructure-to-hcl2 -type DatasourceOutput,Config
package password

import (
	"fmt"

	"github.com/hashicorp/hcl/v2/hcldec"
	"github.com/hashicorp/packer-plugin-sdk/common"
	"github.com/hashicorp/packer-plugin-sdk/hcl2helper"
	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/hashicorp/packer-plugin-sdk/template/config"
	"github.com/zclconf/go-cty/cty"
)

type Datasource struct {
	config Config
}

type Config struct {
	common.PackerConfig `mapstructure:",squash"`
	// The desired length of the generated password. Must be between 15 and
	// 256. The minimum is the NIST SP 800-63B minimum for a password used as
	// a single-factor authenticator. Defaults to 32.
	Length int `mapstructure:"length" required:"false"`
	// Include uppercase alphabet characters in the result. Defaults to true.
	Upper config.Trilean `mapstructure:"upper" required:"false"`
	// Include lowercase alphabet characters in the result. Defaults to true.
	Lower config.Trilean `mapstructure:"lower" required:"false"`
	// Include numeric characters in the result. Defaults to true.
	Numeric config.Trilean `mapstructure:"numeric" required:"false"`
	// Include special characters in the result. These are `-_=+:@.,`, which
	// shells and PowerShell do not interpret inside quoted strings. Use
	// `override_special` to supply a different set. Defaults to true.
	Special config.Trilean `mapstructure:"special" required:"false"`
	// Minimum number of uppercase alphabet characters in the result. Defaults to 0.
	MinUpper int `mapstructure:"min_upper" required:"false"`
	// Minimum number of lowercase alphabet characters in the result. Defaults to 0.
	MinLower int `mapstructure:"min_lower" required:"false"`
	// Minimum number of numeric characters in the result. Defaults to 0.
	MinNumeric int `mapstructure:"min_numeric" required:"false"`
	// Minimum number of special characters in the result. Defaults to 0.
	MinSpecial int `mapstructure:"min_special" required:"false"`
	// Supply your own list of special characters to use for string generation.
	// This overrides the default character list in the special argument.
	// The `special` argument must still be enabled for any overwritten characters to be used in generation.
	// Alphanumeric characters are allowed and count toward `min_special`.
	// Must contain only printable ASCII characters, without duplicates,
	// quotes (`"` or `'`), backslashes (`\`), or spaces.
	// The enabled character classes, together, must provide at least 10
	// distinct characters.
	OverrideSpecial string `mapstructure:"override_special" required:"false"`
}

type DatasourceOutput struct {
	// The generated password. Packer hides this value from its UI and logs.
	// Packer has no state, so a new password is produced on every evaluation,
	// including each `packer build` and `packer validate -evaluate-datasources`
	// run. To reuse a password across runs, pass it in as a `sensitive`
	// variable instead.
	Result string `mapstructure:"result"`
	// A bcrypt hash of the generated password. Packer hides this value from its
	// UI and logs, because a bcrypt hash can be cracked offline.
	// If the generated password is greater than 72 bytes in length, `bcrypt_hash`
	// contains a hash of the first 72 bytes.
	BcryptHash string `mapstructure:"bcrypt_hash"`
}

func (d *Datasource) ConfigSpec() hcldec.ObjectSpec {
	return d.config.FlatMapstructure().HCL2Spec()
}

func (d *Datasource) Configure(raws ...any) error {
	err := config.Decode(&d.config, nil, raws...)
	if err != nil {
		return err
	}

	var errs *packersdk.MultiError

	if d.config.Length == 0 {
		d.config.Length = defaultLength
	}
	if d.config.Length < minLength {
		errs = packersdk.MultiErrorAppend(
			errs,
			fmt.Errorf("the `length` must be at least %d", minLength),
		)
	}
	if d.config.Length > maxLength {
		errs = packersdk.MultiErrorAppend(
			errs,
			fmt.Errorf("the `length` cannot exceed %d", maxLength),
		)
	}

	type classMin struct {
		name    string
		enabled bool
		minName string
		min     int
	}
	classes := []classMin{
		{"upper", classEnabled(d.config.Upper), "min_upper", d.config.MinUpper},
		{"lower", classEnabled(d.config.Lower), "min_lower", d.config.MinLower},
		{"numeric", classEnabled(d.config.Numeric), "min_numeric", d.config.MinNumeric},
		{"special", classEnabled(d.config.Special), "min_special", d.config.MinSpecial},
	}

	anyEnabled := false
	minSum := 0
	for _, class := range classes {
		if class.min < 0 {
			errs = packersdk.MultiErrorAppend(
				errs,
				fmt.Errorf("`%s` cannot be negative", class.minName),
			)
		}
		if !class.enabled && class.min > 0 {
			errs = packersdk.MultiErrorAppend(
				errs,
				fmt.Errorf("`%s` cannot be set when `%s` is false", class.minName, class.name),
			)
		}
		if class.enabled {
			anyEnabled = true
			minSum += class.min
		}
	}
	if !anyEnabled {
		errs = packersdk.MultiErrorAppend(
			errs,
			fmt.Errorf("at least one of `upper`, `lower`, `numeric`, or `special` must be true"),
		)
	}
	if d.config.Length >= minLength && minSum > d.config.Length {
		errs = packersdk.MultiErrorAppend(
			errs,
			fmt.Errorf("the sum of `min_upper`, `min_lower`, `min_numeric`, and `min_special` cannot exceed `length`"),
		)
	}

	if d.config.OverrideSpecial != "" && !classEnabled(d.config.Special) {
		errs = packersdk.MultiErrorAppend(
			errs,
			fmt.Errorf("`override_special` is set but `special` is false"),
		)
	} else if err := validateOverrideSpecial(d.config.OverrideSpecial); err != nil {
		errs = packersdk.MultiErrorAppend(errs, err)
	} else if anyEnabled {
		if n := poolSize(d.spec()); n < minPoolSize {
			errs = packersdk.MultiErrorAppend(
				errs,
				fmt.Errorf("the enabled character classes provide %d distinct characters, but at least %d are required", n, minPoolSize),
			)
		}
	}

	if errs != nil && len(errs.Errors) > 0 {
		return errs
	}
	return nil
}

func (d *Datasource) OutputSpec() hcldec.ObjectSpec {
	return (&DatasourceOutput{}).FlatMapstructure().HCL2Spec()
}

// SensitiveOutputs tells Packer to hide the generated password and its bcrypt
// hash from its UI and logs.
func (d *Datasource) SensitiveOutputs() []string {
	return []string{"result", "bcrypt_hash"}
}

func (d *Datasource) Execute() (cty.Value, error) {
	result, err := generatePassword(d.spec())
	if err != nil {
		return cty.NullVal(cty.EmptyObject), fmt.Errorf("failed to generate password: %w", err)
	}

	hash, err := hashPassword(result)
	if err != nil {
		return cty.NullVal(cty.EmptyObject), fmt.Errorf("failed to hash generated password: %w", err)
	}

	output := DatasourceOutput{
		Result:     result,
		BcryptHash: hash,
	}
	return hcl2helper.HCL2ValueFromConfig(output, d.OutputSpec()), nil
}

func (d *Datasource) spec() passwordSpec {
	return passwordSpec{
		Length:          d.config.Length,
		Upper:           classEnabled(d.config.Upper),
		Lower:           classEnabled(d.config.Lower),
		Numeric:         classEnabled(d.config.Numeric),
		Special:         classEnabled(d.config.Special),
		MinUpper:        d.config.MinUpper,
		MinLower:        d.config.MinLower,
		MinNumeric:      d.config.MinNumeric,
		MinSpecial:      d.config.MinSpecial,
		OverrideSpecial: d.config.OverrideSpecial,
	}
}

func classEnabled(value config.Trilean) bool {
	return !value.False()
}

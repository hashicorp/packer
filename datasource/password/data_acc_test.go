// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

package password

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/acctest"
)

//go:embed test-fixtures/basic.pkr.hcl
var testDatasourceBasic string

//go:embed test-fixtures/custom.pkr.hcl
var testDatasourceCustom string

//go:embed test-fixtures/invalid-length.pkr.hcl
var testDatasourceInvalidLength string

//go:embed test-fixtures/all-disabled.pkr.hcl
var testDatasourceAllDisabled string

//go:embed test-fixtures/min-on-disabled.pkr.hcl
var testDatasourceMinOnDisabled string

func TestAccPasswordDataSource(t *testing.T) {
	tests := []struct {
		Name            string
		Path            string
		Error           bool
		ExpectedOutputs map[string]string
	}{
		{
			Name:  "basic_test",
			Path:  testDatasourceBasic,
			Error: false,
			ExpectedOutputs: map[string]string{
				"password_length": "password_length is 32",
				"result":          "result is <sensitive>",
				"bcrypt_hash":     "bcrypt_hash is <sensitive>",
			},
		},
		{
			Name:  "custom_test",
			Path:  testDatasourceCustom,
			Error: false,
			ExpectedOutputs: map[string]string{
				"password_length": "password_length is 20",
			},
		},
		{
			Name:  "invalid_length",
			Path:  testDatasourceInvalidLength,
			Error: true,
			ExpectedOutputs: map[string]string{
				"error": "the `length` must be at least 15",
			},
		},
		{
			Name:  "all_classes_disabled",
			Path:  testDatasourceAllDisabled,
			Error: true,
			ExpectedOutputs: map[string]string{
				"error": "at least one of `upper`, `lower`, `numeric`, or `special` must be true",
			},
		},
		{
			Name:  "min_on_disabled_class",
			Path:  testDatasourceMinOnDisabled,
			Error: true,
			ExpectedOutputs: map[string]string{
				"error": "`min_special` cannot be set when `special` is false",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			testCase := &acctest.PluginTestCase{
				Name: tt.Name,
				Setup: func() error {
					return nil
				},
				Teardown: func() error {
					return nil
				},
				Template: tt.Path,
				Type:     "password",
				Check: func(buildCommand *exec.Cmd, logfile string) error {
					if buildCommand.ProcessState != nil {
						if buildCommand.ProcessState.ExitCode() != 0 && !tt.Error {
							return fmt.Errorf("Bad exit code. Logfile: %s", logfile)
						}
						if tt.Error && buildCommand.ProcessState.ExitCode() == 0 {
							return fmt.Errorf("Expected Bad exit code.")
						}
					}

					if tt.ExpectedOutputs != nil {
						logs, err := os.Open(logfile)
						if err != nil {
							return fmt.Errorf("Unable find %s", logfile)
						}
						defer func() {
							_ = logs.Close()
						}()

						logsBytes, err := io.ReadAll(logs)
						if err != nil {
							return fmt.Errorf("Unable to read %s", logfile)
						}
						logsString := string(logsBytes)

						for key, val := range tt.ExpectedOutputs {
							if matched, _ := regexp.MatchString(val+".*", logsString); !matched {
								t.Fatalf(
									"logs doesn't contain expected log %v with value %v in %q",
									key,
									val,
									logsString)
							}
						}
					}

					return nil
				},
			}
			acctest.TestPlugin(t, testCase)
		})
	}
}

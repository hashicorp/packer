// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

package password

import (
	"bytes"
	"sort"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestGeneratePassword(t *testing.T) {
	tests := []struct {
		name    string
		spec    passwordSpec
		wantErr string
		check   func(t *testing.T, result string)
	}{
		{
			name: "default classes and length",
			spec: passwordSpec{
				Length:  32,
				Upper:   true,
				Lower:   true,
				Numeric: true,
				Special: true,
			},
			check: func(t *testing.T, result string) {
				assertLength(t, result, 32)
				assertCharset(t, result, upperChars+lowerChars+numericChars+defaultSpecialChars)
			},
		},
		{
			name: "numeric only",
			spec: passwordSpec{
				Length:  16,
				Numeric: true,
			},
			check: func(t *testing.T, result string) {
				assertLength(t, result, 16)
				assertCharset(t, result, numericChars)
			},
		},
		{
			name: "upper only",
			spec: passwordSpec{
				Length: 12,
				Upper:  true,
			},
			check: func(t *testing.T, result string) {
				assertLength(t, result, 12)
				assertCharset(t, result, upperChars)
			},
		},
		{
			name: "minimums are satisfied",
			spec: passwordSpec{
				Length:     12,
				Upper:      true,
				Lower:      true,
				Numeric:    true,
				Special:    true,
				MinUpper:   2,
				MinLower:   2,
				MinNumeric: 2,
				MinSpecial: 2,
			},
			check: func(t *testing.T, result string) {
				assertLength(t, result, 12)
				if countIn(result, upperChars) < 2 {
					t.Fatalf("expected at least 2 uppercase characters in %q", result)
				}
				if countIn(result, lowerChars) < 2 {
					t.Fatalf("expected at least 2 lowercase characters in %q", result)
				}
				if countIn(result, numericChars) < 2 {
					t.Fatalf("expected at least 2 numeric characters in %q", result)
				}
				if countIn(result, defaultSpecialChars) < 2 {
					t.Fatalf("expected at least 2 special characters in %q", result)
				}
			},
		},
		{
			name: "minimum equals length",
			spec: passwordSpec{
				Length:     8,
				Numeric:    true,
				Special:    true,
				MinNumeric: 8,
			},
			check: func(t *testing.T, result string) {
				assertLength(t, result, 8)
				assertCharset(t, result, numericChars)
			},
		},
		{
			name: "override special characters",
			spec: passwordSpec{
				Length:          10,
				Special:         true,
				MinSpecial:      10,
				OverrideSpecial: "~!@",
			},
			check: func(t *testing.T, result string) {
				assertLength(t, result, 10)
				assertCharset(t, result, "~!@")
			},
		},
		{
			name:    "empty character set",
			spec:    passwordSpec{Length: 10},
			wantErr: "at least one of `upper`, `lower`, `numeric`, or `special` must be true",
		},
		{
			name: "minimums exceed length",
			spec: passwordSpec{
				Length:   3,
				Upper:    true,
				Lower:    true,
				MinUpper: 2,
				MinLower: 2,
			},
			wantErr: "cannot exceed `length`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := generatePassword(tt.spec)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got result %q", tt.wantErr, result)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("generatePassword: %s", err)
			}
			tt.check(t, result)
		})
	}
}

func TestHashPassword(t *testing.T) {
	password := "S0me-Test-Pass!"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword: %s", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		t.Fatalf("bcrypt hash did not match password: %s", err)
	}
}

func TestHashPasswordTruncates(t *testing.T) {
	password := strings.Repeat("a", bcryptTruncateBytes+8)
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword: %s", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password[:bcryptTruncateBytes])); err != nil {
		t.Fatalf("expected hash of the first %d bytes: %s", bcryptTruncateBytes, err)
	}
}

func TestValidateOverrideSpecial(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr string
	}{
		{name: "empty is unset", value: ""},
		{name: "printable ascii", value: "~!@"},
		{name: "duplicates", value: "!!", wantErr: "duplicate"},
		{name: "non-ascii", value: "é", wantErr: "printable ASCII"},
		{name: "control character", value: "!\n@", wantErr: "printable ASCII"},
		{name: "double quote", value: `!"`, wantErr: "cannot contain quotes, backslashes, or spaces"},
		{name: "single quote", value: "!'", wantErr: "cannot contain quotes, backslashes, or spaces"},
		{name: "backslash", value: `!\`, wantErr: "cannot contain quotes, backslashes, or spaces"},
		{name: "space", value: "! ", wantErr: "cannot contain quotes, backslashes, or spaces"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateOverrideSpecial(tt.value)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %s", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("expected error containing %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %q", tt.wantErr, err.Error())
			}
		})
	}
}

func TestShufflePreservesCharacters(t *testing.T) {
	input := []byte("abcdefghij")
	original := string(input)
	if err := shuffle(input); err != nil {
		t.Fatalf("shuffle: %s", err)
	}
	got := append([]byte(nil), input...)
	want := []byte(original)
	sort.Slice(got, func(i, j int) bool { return got[i] < got[j] })
	sort.Slice(want, func(i, j int) bool { return want[i] < want[j] })
	if !bytes.Equal(got, want) {
		t.Fatalf("shuffle changed character multiset: got %q from %q", input, original)
	}
}

func TestShufflePermutes(t *testing.T) {
	// Over many shuffles, every character should reach the first position.
	// The chance that any one never does in 200 shuffles is about 7e-9.
	const input = "abcdefghij"
	seen := make(map[byte]bool, len(input))
	for i := 0; i < 200; i++ {
		buf := []byte(input)
		if err := shuffle(buf); err != nil {
			t.Fatalf("shuffle: %s", err)
		}
		seen[buf[0]] = true
	}
	if len(seen) != len(input) {
		t.Fatalf("only %d of %d characters reached the first position", len(seen), len(input))
	}
}

func assertLength(t *testing.T, result string, want int) {
	t.Helper()
	if len(result) != want {
		t.Fatalf("got length %d, want %d", len(result), want)
	}
}

func assertCharset(t *testing.T, result, charset string) {
	t.Helper()
	for _, r := range result {
		if !strings.ContainsRune(charset, r) {
			t.Fatalf("character %q is not in allowed charset %q", r, charset)
		}
	}
}

func countIn(value, set string) int {
	n := 0
	for _, r := range value {
		if strings.ContainsRune(set, r) {
			n++
		}
	}
	return n
}

func TestPoolSize(t *testing.T) {
	tests := []struct {
		name string
		spec passwordSpec
		want int
	}{
		{"all classes", passwordSpec{Upper: true, Lower: true, Numeric: true, Special: true}, 26 + 26 + 10 + len(defaultSpecialChars)},
		{"numeric only", passwordSpec{Numeric: true}, 10},
		{"override only", passwordSpec{Special: true, OverrideSpecial: "Q"}, 1},
		{"override overlaps lowercase", passwordSpec{Lower: true, Special: true, OverrideSpecial: "abc!"}, 27},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := poolSize(tt.spec); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDefaultSpecialCharsAreShellSafe(t *testing.T) {
	// Characters that POSIX shells, PowerShell, or cmd.exe interpret inside
	// quoted strings, or that end a quoted string.
	const unsafe = "$`\"'\\!%^&*?()[]{}<>;|#~ "
	if strings.ContainsAny(defaultSpecialChars, unsafe) {
		t.Fatalf("default special characters %q contain a character from %q", defaultSpecialChars, unsafe)
	}
	if err := validateOverrideSpecial(defaultSpecialChars); err != nil {
		t.Fatalf("default special characters must also be valid as override_special: %s", err)
	}
}

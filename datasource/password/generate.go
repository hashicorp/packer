// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

package password

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

const (
	defaultLength = 32
	// minLength follows the NIST SP 800-63B Revision 4 minimum for passwords
	// used as a single-factor authenticator. It also keeps the result long
	// enough that redacting it from Packer's UI and logs does not hide
	// unrelated short strings.
	minLength = 15
	// maxLength is above the password limits of common operating systems,
	// such as 127 characters on Windows, and bounds generation time and the
	// size of the secret that Packer redacts from its UI and logs.
	maxLength = 256
	// minPoolSize is the fewest distinct characters a password may be drawn
	// from, so that a long password is also a hard one to guess.
	minPoolSize         = 10
	bcryptTruncateBytes = 72
	numericChars        = "0123456789"
	lowerChars          = "abcdefghijklmnopqrstuvwxyz"
	upperChars          = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// defaultSpecialChars contains only characters that POSIX shells,
	// PowerShell, and cmd.exe do not interpret inside quoted strings, so a
	// password interpolated into a script is not silently changed.
	defaultSpecialChars = "-_=+:@.,"
)

type passwordSpec struct {
	Length          int
	Upper           bool
	Lower           bool
	Numeric         bool
	Special         bool
	MinUpper        int
	MinLower        int
	MinNumeric      int
	MinSpecial      int
	OverrideSpecial string
}

func generatePassword(spec passwordSpec) (string, error) {
	special := defaultSpecialChars
	if spec.OverrideSpecial != "" {
		special = spec.OverrideSpecial
	}

	var charset string
	type classReq struct {
		chars string
		min   int
	}
	var required []classReq

	if spec.Upper {
		charset += upperChars
		required = append(required, classReq{upperChars, spec.MinUpper})
	}
	if spec.Lower {
		charset += lowerChars
		required = append(required, classReq{lowerChars, spec.MinLower})
	}
	if spec.Numeric {
		charset += numericChars
		required = append(required, classReq{numericChars, spec.MinNumeric})
	}
	if spec.Special {
		charset += special
		required = append(required, classReq{special, spec.MinSpecial})
	}

	if charset == "" {
		return "", fmt.Errorf("at least one of `upper`, `lower`, `numeric`, or `special` must be true")
	}

	minSum := 0
	for _, req := range required {
		minSum += req.min
	}
	if minSum > spec.Length {
		return "", fmt.Errorf("the sum of `min_upper`, `min_lower`, `min_numeric`, and `min_special` cannot exceed `length`")
	}

	result := make([]byte, 0, spec.Length)
	for _, req := range required {
		part, err := randomBytes(req.chars, req.min)
		if err != nil {
			return "", err
		}
		result = append(result, part...)
	}

	rest, err := randomBytes(charset, spec.Length-minSum)
	if err != nil {
		return "", err
	}
	result = append(result, rest...)

	if err := shuffle(result); err != nil {
		return "", err
	}

	return string(result), nil
}

func randomBytes(charset string, n int) ([]byte, error) {
	if n == 0 {
		return []byte{}, nil
	}
	if n < 0 {
		return nil, fmt.Errorf("cannot generate a negative number of characters")
	}
	if charset == "" {
		return nil, fmt.Errorf("the character set specified is empty")
	}

	out := make([]byte, n)
	size := big.NewInt(int64(len(charset)))
	for i := range out {
		idx, err := rand.Int(rand.Reader, size)
		if err != nil {
			return nil, err
		}
		out[i] = charset[idx.Int64()]
	}
	return out, nil
}

func shuffle(buf []byte) error {
	for i := len(buf) - 1; i > 0; i-- {
		jBig, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return err
		}
		j := int(jBig.Int64())
		buf[i], buf[j] = buf[j], buf[i]
	}
	return nil
}

func hashPassword(password string) (string, error) {
	toHash := []byte(password)
	if len(toHash) > bcryptTruncateBytes {
		toHash = toHash[:bcryptTruncateBytes]
	}

	hash, err := bcrypt.GenerateFromPassword(toHash, bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// poolSize returns the number of distinct characters that the enabled
// character classes allow.
func poolSize(spec passwordSpec) int {
	special := defaultSpecialChars
	if spec.OverrideSpecial != "" {
		special = spec.OverrideSpecial
	}

	var charset string
	if spec.Upper {
		charset += upperChars
	}
	if spec.Lower {
		charset += lowerChars
	}
	if spec.Numeric {
		charset += numericChars
	}
	if spec.Special {
		charset += special
	}

	seen := make(map[rune]struct{}, len(charset))
	for _, r := range charset {
		seen[r] = struct{}{}
	}
	return len(seen)
}

func validateOverrideSpecial(value string) error {
	if value == "" {
		return nil
	}

	seen := make(map[rune]struct{}, len(value))
	for _, r := range value {
		if r < ' ' || r >= unicode.MaxASCII {
			return fmt.Errorf("`override_special` must contain only printable ASCII characters")
		}
		// Go and HCL escape double quotes and backslashes when they quote a
		// value, so a password containing them could slip past log
		// redaction. Single quotes and spaces end or split a quoted or
		// unquoted string in a script, which changes the password or exposes
		// part of it in an error message.
		switch r {
		case '"', '\\', '\'', ' ':
			return fmt.Errorf("`override_special` cannot contain quotes, backslashes, or spaces")
		}
		if _, exists := seen[r]; exists {
			return fmt.Errorf("`override_special` cannot contain duplicate characters")
		}
		seen[r] = struct{}{}
	}
	return nil
}

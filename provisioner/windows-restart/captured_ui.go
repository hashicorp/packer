// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

package restart

import (
	"fmt"
	"io"
	"log"

	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

// capturedUi writes command output to the log instead of the ui, and keeps it
// to show on the ui later with Replay.
type capturedUi struct {
	ui    packersdk.Ui
	lines []capturedLine
}

type capturedLine struct {
	text    string
	isError bool
}

// Replay shows the captured output on the ui.
func (u *capturedUi) Replay() {
	for _, line := range u.lines {
		if line.isError {
			u.ui.Error(line.text)
		} else {
			u.ui.Say(line.text)
		}
	}
}

func (u *capturedUi) capture(text string, isError bool) {
	log.Printf("[captured] %s", text)
	u.lines = append(u.lines, capturedLine{text: text, isError: isError})
}

func (u *capturedUi) Ask(s string) (string, error) {
	return u.ui.Ask(s)
}

func (u *capturedUi) Askf(s string, args ...any) (string, error) {
	return u.ui.Askf(s, args...)
}

func (u *capturedUi) Say(s string) {
	u.capture(s, false)
}

func (u *capturedUi) Sayf(s string, args ...any) {
	u.capture(fmt.Sprintf(s, args...), false)
}

func (u *capturedUi) Message(s string) {
	u.capture(s, false)
}

func (u *capturedUi) Error(s string) {
	u.capture(s, true)
}

func (u *capturedUi) Errorf(s string, args ...any) {
	u.capture(fmt.Sprintf(s, args...), true)
}

func (u *capturedUi) Machine(t string, args ...string) {
	u.ui.Machine(t, args...)
}

func (u *capturedUi) TrackProgress(src string, currentSize, totalSize int64, stream io.ReadCloser) io.ReadCloser {
	return u.ui.TrackProgress(src, currentSize, totalSize, stream)
}

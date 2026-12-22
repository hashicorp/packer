// Copyright IBM Corp. 2024, 2026
// SPDX-License-Identifier: BUSL-1.1

package packer

import (
	"os/exec"
	"reflect"
	"testing"

	packersdk "github.com/hashicorp/packer-plugin-sdk/packer"
)

func TestDatasource_NoExist(t *testing.T) {
	c := NewClient(&PluginClientConfig{Cmd: exec.Command("i-should-not-exist")})
	defer c.Kill()

	_, err := c.Datasource()
	if err == nil {
		t.Fatal("should have error")
	}
}

func TestDatasource_Good(t *testing.T) {
	c := NewClient(&PluginClientConfig{Cmd: helperProcess("datasource")})
	defer c.Kill()

	_, err := c.Datasource()
	if err != nil {
		t.Fatalf("should not have error: %s", err)
	}
}

func TestDatasource_SensitiveOutputs(t *testing.T) {
	c := NewClient(&PluginClientConfig{Cmd: helperProcess("datasource")})
	defer c.Kill()

	tests := []struct {
		name string
		d    packersdk.Datasource
		want []string
	}{
		{
			name: "declared",
			d:    &packersdk.MockDatasource{SensitiveOutputNames: []string{"foo"}},
			want: []string{"foo"},
		},
		{
			name: "none declared",
			d:    &packersdk.MockDatasource{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ds := &cmdDatasource{d: tt.d, client: c}
			if got := ds.SensitiveOutputs(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got sensitive outputs %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDatasource_SensitiveOutputsOverRPC(t *testing.T) {
	c := NewClient(&PluginClientConfig{Cmd: helperProcess("datasource")})
	defer c.Kill()

	ds, err := c.Datasource()
	if err != nil {
		t.Fatalf("should not have error: %s", err)
	}
	s, ok := ds.(packersdk.SensitiveOutputer)
	if !ok {
		t.Fatal("datasource client should implement SensitiveOutputer")
	}
	if got := s.SensitiveOutputs(); len(got) != 0 {
		t.Fatalf("got sensitive outputs %#v, want none", got)
	}
}

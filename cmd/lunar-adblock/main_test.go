package main

import (
	"reflect"
	"testing"
)

func TestSplitOwnFlags(t *testing.T) {
	tests := []struct {
		name     string
		argv     []string
		wantFlag bool
		wantRest []string
	}{
		{
			name:     "no flags",
			argv:     []string{"--some-chromium-flag"},
			wantFlag: false,
			wantRest: []string{"--some-chromium-flag"},
		},
		{
			name:     "double-dash auto-launch",
			argv:     []string{"--auto-launch", "--other"},
			wantFlag: true,
			wantRest: []string{"--other"},
		},
		{
			name:     "single-dash auto-launch",
			argv:     []string{"-auto-launch"},
			wantFlag: true,
			wantRest: []string{},
		},
		{
			name:     "mixed args",
			argv:     []string{"--foo", "--auto-launch", "--bar", "-auto-launch"},
			wantFlag: true,
			wantRest: []string{"--foo", "--bar"},
		},
		{
			name:     "empty argv",
			argv:     nil,
			wantFlag: false,
			wantRest: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, rest := splitOwnFlags(tt.argv)
			if got.autoLaunch != tt.wantFlag {
				t.Errorf("autoLaunch = %v, want %v", got.autoLaunch, tt.wantFlag)
			}
			if !reflect.DeepEqual(rest, tt.wantRest) {
				t.Errorf("rest = %v, want %v", rest, tt.wantRest)
			}
		})
	}
}

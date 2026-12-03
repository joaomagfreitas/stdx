package slicesx_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/joaomagfreitas/stdx/slicesx"
)

func TestMap(t *testing.T) {
	testCases := []struct {
		transform func(string) string
		desc      string
		input     []string
		output    []string
	}{
		{
			desc:   "returns nil if nil slice is passed",
			input:  nil,
			output: nil,
			transform: func(s string) string {
				return s
			},
		},
		{
			desc:   "applies mapper callback with input slice",
			input:  []string{"foo", "bar"},
			output: []string{"FOO", "BAR"},
			transform: func(s string) string {
				return strings.ToUpper(s)
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			if o := slicesx.Map(tC.input, tC.transform); !slices.Equal(tC.output, o) {
				t.Fail()
			}
		})
	}
}

func TestMapIndexed(t *testing.T) {
	testCases := []struct {
		transform func(int, string) string
		desc      string
		input     []string
		output    []string
	}{
		{
			desc:   "returns nil if nil slice is passed",
			input:  nil,
			output: nil,
			transform: func(idx int, s string) string {
				return s
			},
		},
		{
			desc:   "applies mapper callback with input slice",
			input:  []string{"foo", "bar"},
			output: []string{"FOO", "BAR"},
			transform: func(idx int, s string) string {
				return strings.ToUpper(s)
			},
		},
		{
			desc:   "passes the right index positions",
			input:  []string{"foo", "bar"},
			output: []string{"foo-0", "bar-1"},
			transform: func(idx int, s string) string {
				return fmt.Sprintf("%s-%d", s, idx)
			},
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			if o := slicesx.MapIndexed(tC.input, tC.transform); !slices.Equal(tC.output, o) {
				t.Fail()
			}
		})
	}
}

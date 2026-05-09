// Copyright The Forgejo Authors.
// SPDX-License-Identifier: MIT

package forgejo

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestActions_getLabels(t *testing.T) {
	type testCase struct {
		args     []string
		hasError bool
		labels   []string
	}
	type resultType struct {
		labels []string
		err    error
	}

	cases := []testCase{
		{
			args:     []string{"x"},
			hasError: false,
			labels:   []string{""},
		}, {
			args:     []string{"x", "--labels", "a,b"},
			hasError: false,
			labels:   []string{"a", "b"},
		}, {
			args:     []string{"x", "--keep-labels"},
			hasError: false,
			labels:   []string{},
		}, {
			args:     []string{"x", "--keep-labels", "--labels", "a,b"},
			hasError: true,
			labels:   []string{},
		}, {
			// this edge-case exists because that's what actually happens
			// when no '--labels ...' options are present
			args:     []string{"x", "--keep-labels", "--labels", ""},
			hasError: false,
			labels:   []string{},
		},
	}

	flags := SubcmdActionsRegister(t.Context()).Flags
	for _, c := range cases {
		t.Run(fmt.Sprintf("args: %v", c.args), func(t *testing.T) {
			// Create a copy of command to test
			var result *resultType
			app := cli.Command{}
			app.Flags = flags
			app.Action = func(_ context.Context, ctx *cli.Command) error {
				labels, err := getLabels(ctx)
				result = &resultType{labels, err}
				return nil
			}

			// Run it
			_ = app.Run(t.Context(), c.args)

			// Test the results
			require.NotNil(t, result)
			assert.Equal(t, c.labels, result.labels)
			if c.hasError {
				require.Error(t, result.err)
			} else {
				assert.NoError(t, result.err)
			}
		})
	}
}

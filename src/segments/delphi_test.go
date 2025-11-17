package segments

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDelphi(t *testing.T) {
	cases := []struct {
		Case           string
		ExpectedString string
		Version        string
	}{
		{
			Case:           "Free Pascal 3.2.2",
			ExpectedString: "3.2.2",
			Version:        "3.2.2",
		},
		{
			Case:           "Free Pascal 3.0.4",
			ExpectedString: "3.0.4",
			Version:        "3.0.4",
		},
		{
			Case:           "Free Pascal 2.6.4",
			ExpectedString: "2.6.4",
			Version:        "2.6.4",
		},
	}
	for _, tc := range cases {
		params := &mockedLanguageParams{
			cmd:           "fpc",
			versionParam:  "-iV",
			versionOutput: tc.Version,
			extension:     "*.pas",
		}
		env, props := getMockedLanguageEnv(params)
		d := &Delphi{}
		d.Init(props, env)
		assert.True(t, d.Enabled(), fmt.Sprintf("Failed in case: %s", tc.Case))
		assert.Equal(t, tc.ExpectedString, renderTemplate(env, d.Template(), d), fmt.Sprintf("Failed in case: %s", tc.Case))
	}
}

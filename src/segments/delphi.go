package segments

type Delphi struct {
	Language
}

func (d *Delphi) Template() string {
	return languageTemplate
}

func (d *Delphi) Enabled() bool {
	d.extensions = []string{
		"*.pas",
		"*.dpr",
		"*.dpk",
		"*.pp",
		"*.lpr",
		"*.dproj",
	}
	d.commands = []*cmd{
		{
			executable: "fpc",
			args:       []string{"-iV"},
			regex:      `(?P<version>(?P<major>[0-9]+)\.(?P<minor>[0-9]+)\.(?P<patch>[0-9]+))`,
		},
	}

	return d.Language.Enabled()
}

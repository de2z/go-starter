package generator

import "io/fs"

func Generate(src fs.FS, opts Options) error {
	if err := opts.Validate(src); err != nil {
		return err
	}

	if err := checkTarget(opts.Dir); err != nil {
		return err
	}

	return nil
}

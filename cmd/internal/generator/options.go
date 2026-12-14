package generator

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
)

type Options struct {
	Name     string
	Module   string
	Template string
	Dir      string
}

var validName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func (o Options) Validate(src fs.FS) error {
	var errs []error

	if !validName.MatchString(o.Name) {
		errs = append(errs, fmt.Errorf("invalid name %q: use lowercase letters, digits and -", o.Name))
	}

	if o.Module == "" {
		errs = append(errs, errors.New("module cannot be empty"))
	} else if strings.ContainsAny(o.Module, " \t") {
		errs = append(errs, fmt.Errorf("module %q must not contain spaces", o.Module))
	}

	if _, err := fs.Stat(src, "templates/"+o.Template+"/cmd/api"); err != nil {
		errs = append(errs, fmt.Errorf("unknown template %q", o.Template))
	}
	return errors.Join(errs...)
}

func checkTarget(dir string) error {
	entries, err := os.ReadDir(dir)

	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read target dir: %w", err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("target directory %q is not empty", dir)
	}

	return nil
}

func (o Options) dbName() string {
	return strings.ReplaceAll(o.Name, "-", "_")
}

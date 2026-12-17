package appbrand

import (
	"fmt"
	"io/fs"
	"path"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
)

type face struct {
	Family, File, Weight, LicenceName string
	Data, Licence                     []byte
	custom                            bool
}

// A pack may include its own faces. Look there before trying Label's
// collection. Keep the licence beside the normal face in both cases.
func font(pack fs.FS, family string) (face, error) {
	kit, err := fs.Sub(brands.Files(), "brands")
	if err != nil {
		return face{}, err
	}
	for _, source := range []struct {
		files    fs.FS
		css, dir string
	}{
		{pack, "brand.css", ""},
		{kit, "fonts/fonts.css", "fonts"},
	} {
		css, err := fs.ReadFile(source.files, source.css)
		if err != nil {
			return face{}, err
		}
		for _, f := range contract.FontFaces(string(css)) {
			if f.Family != family || f.Style != "normal" || f.File == "" {
				continue
			}
			data, err := fs.ReadFile(source.files, path.Join(source.dir, f.File))
			if err != nil {
				return face{}, err
			}
			licence := contract.FontLicence(source.files, family)
			if licence == "" {
				return face{}, fmt.Errorf("no licence for %q beside its font", family)
			}
			lic, err := fs.ReadFile(source.files, licence)
			if err != nil {
				return face{}, err
			}
			return face{family, path.Base(f.File), f.Weight, path.Base(licence), data, lic, source.dir == ""}, nil
		}
	}
	return face{}, fmt.Errorf("neither the pack nor Label serves the font %q", family)
}

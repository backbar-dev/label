package appbrand

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func generateFixture(t *testing.T, raw []byte, pack fs.FS) (Output, error) {
	t.Helper()
	i, err := parse(raw)
	if err != nil {
		return Output{}, err
	}
	var local fstest.MapFS
	if i.Pack.Name != "" {
		local = stamped(t, pack, i.Pack)
	}
	return Generate(appFiles(raw, local))
}

func appFiles(raw []byte, pack fstest.MapFS) fstest.MapFS {
	files := fstest.MapFS{"brand.yaml": {Data: raw}}
	for p, f := range pack {
		files["pack/"+p] = f
	}
	return files
}

func stamped(t *testing.T, pack fs.FS, ref PackRef) fstest.MapFS {
	t.Helper()
	files := fstest.MapFS{}
	src := Source{Module: ref.Module, Version: ref.Version, Pack: ref.Name, Sum: "h1:fixture", Files: map[string]string{}}
	err := fs.WalkDir(pack, ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || p == SourceFile {
			return err
		}
		b, err := fs.ReadFile(pack, p)
		if err != nil {
			return err
		}
		files[p] = &fstest.MapFile{Data: b}
		src.Files[p] = SHA256(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	files[SourceFile] = &fstest.MapFile{Data: src.Bytes()}
	return files
}

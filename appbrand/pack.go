package appbrand

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"slices"
	"sort"
	"strings"

	brands "github.com/backbar-dev/label"
	"github.com/backbar-dev/label/contract"
)

// A pack is an organisation's shared brand: its colours, heading font and
// header motif, the same as its static sites use. brand.yaml names one with
// pack; make pack copies it into brand/pack/, and everything here reads
// that copy. The fonts come from Label, which every pack shares.

// packFontDir is where make generate copies the pack's heading font, so that
// the app serves it from its own files under the CSP.
const packFontDir = "fonts/pack"

// SourceFile records, in brand/pack/, where the copy came from.
const SourceFile = "SOURCE"

// keptFiles are the files in brand/pack/ that are not the pack's own.
var keptFiles = []string{"README.md", SourceFile}

// Source is brand/pack/SOURCE.
type Source struct {
	Module, Version, Pack, Sum string
	// Files maps each copied file to its SHA-256.
	Files map[string]string
}

// Bytes writes SOURCE.
func (s Source) Bytes() []byte {
	var b bytes.Buffer
	b.WriteString("# Copied by make pack from the release below. Do not edit: run make pack.\n")
	fmt.Fprintf(&b, "module %s\nversion %s\npack %s\nsum %s\n", s.Module, s.Version, s.Pack, s.Sum)
	names := make([]string, 0, len(s.Files))
	for n := range s.Files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, "file %s %s\n", n, s.Files[n])
	}
	return b.Bytes()
}

// readSource parses SOURCE.
func readSource(fsys fs.FS) (Source, error) {
	s := Source{Files: map[string]string{}}
	b, err := fs.ReadFile(fsys, SourceFile)
	if err != nil {
		return s, err
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		switch {
		case f[0] == "module" && len(f) == 2:
			s.Module = f[1]
		case f[0] == "version" && len(f) == 2:
			s.Version = f[1]
		case f[0] == "pack" && len(f) == 2:
			s.Pack = f[1]
		case f[0] == "sum" && len(f) == 2:
			s.Sum = f[1]
		case f[0] == "file" && len(f) == 3:
			s.Files[f[1]] = f[2]
		default:
			return s, fmt.Errorf("brand/pack/SOURCE: cannot read the line %q", sc.Text())
		}
	}
	return s, sc.Err()
}

// SHA256 is a file's checksum as SOURCE records it.
func SHA256(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

// checkCopy confirms that brand/pack/ holds the pack that ref names,
// unchanged since make pack copied it, and that the pack meets the brand
// pack contract.
func checkCopy(fsys fs.FS, ref PackRef) error {
	again := "Run make pack, then make generate, and commit brand/."
	src, err := readSource(fsys)
	if err != nil {
		return fmt.Errorf("brand.yaml names the pack %s from %s %s, but brand/pack/ holds no copy of it. %s", ref.Name, ref.Module, ref.Version, again)
	}
	if src.Module != ref.Module || src.Version != ref.Version || src.Pack != ref.Name {
		return fmt.Errorf("brand.yaml names the pack %s from %s %s, but brand/pack/ holds %s from %s %s. %s", ref.Name, ref.Module, ref.Version, src.Pack, src.Module, src.Version, again)
	}
	for _, f := range brands.Required {
		if src.Files[f] == "" {
			return fmt.Errorf("brand/pack/SOURCE does not list %s. %s", f, again)
		}
	}
	for f, sum := range src.Files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return fmt.Errorf("brand/pack/%s is missing. %s", f, again)
		}
		if SHA256(b) != sum {
			return fmt.Errorf("brand/pack/%s differs from the copy that make pack made. Change the pack in its own repository, not here. %s", f, again)
		}
	}
	err = fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if src.Files[p] == "" && !slices.Contains(keptFiles, p) {
			return fmt.Errorf("brand/pack/%s is not part of the pack. %s", p, again)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if problems := contract.Pack(fsys, ref.Name); len(problems) > 0 {
		var lines []string
		for _, p := range problems {
			lines = append(lines, "  - "+p.String())
		}
		return fmt.Errorf("the pack %s from %s %s does not meet the brand pack contract:\n%s\nFix it in the pack's own repository and release it, then change pack.version and run make pack", ref.Name, ref.Module, ref.Version, strings.Join(lines, "\n"))
	}
	return nil
}

func readPackInfo(fsys fs.FS) (brands.Info, error) {
	b, err := fs.ReadFile(fsys, "brand.yaml")
	if err != nil {
		return brands.Info{}, fmt.Errorf("brand/pack/brand.yaml is missing: run make pack")
	}
	return contract.ReadInfo(b)
}

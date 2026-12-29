package dotfiles

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"go.letkode.cl/selves/internal/buildinfo"
)

// The ways a history operation can be refused.
var (
	ErrNoHistory  = errors.New("no history")
	ErrBadArchive = errors.New("unexpected path in archive")
)

// Backup archives projects, plans and history of base and every profile.
func (e Env) Backup(out string) error {
	s := e.Store
	var roots []string
	homes := []string{s.Claude()}
	for _, name := range s.List() {
		homes = append(homes, s.Dir(name))
	}
	for _, home := range homes {
		for _, f := range []string{"projects", "plans", "history.jsonl"} {
			if p := filepath.Join(home, f); there(p) {
				roots = append(roots, p)
			}
		}
	}
	if len(roots) == 0 {
		return ErrNoHistory
	}
	tmp, err := os.CreateTemp(filepath.Dir(out), "."+buildinfo.Name+"-tmp.*") // mode 0600
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	zw := gzip.NewWriter(tmp)
	tw := tar.NewWriter(zw)
	for _, root := range roots {
		if err := addTree(tw, s.Home, root); err != nil {
			return err
		}
	}
	for _, c := range []io.Closer{tw, zw, tmp} {
		if err := c.Close(); err != nil {
			return err
		}
	}
	return os.Rename(tmp.Name(), out)
}

func addTree(tw *tar.Writer, home, root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		link := ""
		if d.Type()&fs.ModeSymlink != 0 {
			if link, err = os.Readlink(p); err != nil {
				return err
			}
		} else if !d.IsDir() && !d.Type().IsRegular() {
			return nil
		}
		h, err := tar.FileInfoHeader(info, link)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(home, p)
		if err != nil {
			return err
		}
		h.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(h); err != nil || !d.Type().IsRegular() {
			return err
		}
		f, err := os.Open(p) //nolint:gosec // history of the user
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		// A session may be appending: copy what the header announced.
		_, err = io.CopyN(tw, f, h.Size)
		return err
	})
}

var insideClaude = regexp.MustCompile(`^\.claude(-[A-Za-z][A-Za-z0-9_-]*)?(/|$)`)

func readArchive(file string, fn func(*tar.Header, io.Reader) error) error {
	f, err := os.Open(file) //nolint:gosec // the archive the user names
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := fn(h, tr); err != nil {
			return err
		}
	}
}

// Restore extracts a history archive into the home folder. Nothing is written
// unless every entry stays inside ~/.claude*. It returns the rejected path.
func (e Env) Restore(file string) (string, error) {
	bad := ""
	var names, links []string
	err := readArchive(file, func(h *tar.Header, _ io.Reader) error {
		name := strings.TrimSuffix(h.Name, "/")
		known := h.Typeflag == tar.TypeReg || h.Typeflag == tar.TypeDir || h.Typeflag == tar.TypeSymlink
		if !known || !insideClaude.MatchString(name) || path.Clean(name) != name || strings.Contains(name, `\`) {
			bad = h.Name
			return ErrBadArchive
		}
		names = append(names, name)
		if h.Typeflag == tar.TypeSymlink {
			links = append(links, name+"/")
		}
		return nil
	})
	if err != nil {
		return bad, err
	}
	// A link from the archive must not redirect the files that follow it.
	for _, name := range names {
		for _, l := range links {
			if strings.HasPrefix(name, l) {
				return name, ErrBadArchive
			}
		}
	}
	return "", readArchive(file, func(h *tar.Header, r io.Reader) error {
		to := filepath.Join(e.Store.Home, filepath.FromSlash(h.Name))
		mode := h.FileInfo().Mode().Perm()
		if h.Typeflag == tar.TypeDir {
			return os.MkdirAll(to, mode|0o700)
		}
		if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			return err
		}
		if err := os.Remove(to); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if h.Typeflag == tar.TypeSymlink {
			return os.Symlink(h.Linkname, to)
		}
		out, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode) //nolint:gosec // validated above
		if err != nil {
			return err
		}
		_, err = io.Copy(out, r) //nolint:gosec // the user's own backup
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		return err
	})
}

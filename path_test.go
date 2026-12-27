package fagusbin

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func requireProgram(t *testing.T) {
	t.Helper()
	if len(packed) == 0 {
		t.Skip("no program is bundled for this platform")
	}
}

func mustPathIn(t *testing.T, dir string) string {
	t.Helper()
	path, err := PathIn(dir)
	if err != nil {
		t.Fatalf("PathIn: %v", err)
	}
	return path
}

func assertOnlyProgram(t *testing.T, path string) {
	t.Helper()
	if !matches(path) {
		t.Errorf("%s does not hold the program", path)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Errorf("unexpected files beside the program: %v", entries)
	}
}

func TestPathInExistingProgram(t *testing.T) {
	requireProgram(t)
	past := time.Now().Add(-time.Hour).Truncate(time.Second)

	tests := []struct {
		name      string
		damage    bool
		rewritten bool
	}{
		{"intact file is reused", false, false},
		{"damaged file is replaced", true, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := mustPathIn(t, dir)
			if tc.damage {
				if err := os.WriteFile(path, []byte("broken"), 0o700); err != nil {
					t.Fatalf("WriteFile: %v", err)
				}
			}
			if err := os.Chtimes(path, past, past); err != nil {
				t.Fatalf("Chtimes: %v", err)
			}

			if got := mustPathIn(t, dir); got != path {
				t.Fatalf("path changed from %s to %s", path, got)
			}
			info, err := os.Stat(path)
			if err != nil {
				t.Fatalf("Stat: %v", err)
			}
			if rewritten := !info.ModTime().Equal(past); rewritten != tc.rewritten {
				t.Errorf("rewritten = %v, want %v", rewritten, tc.rewritten)
			}
			assertOnlyProgram(t, path)
		})
	}
}

func TestPathInConcurrent(t *testing.T) {
	requireProgram(t)
	dir := t.TempDir()

	const callers = 16
	var wg sync.WaitGroup
	paths := make([]string, callers)
	errs := make([]error, callers)
	for i := range callers {
		wg.Go(func() {
			paths[i], errs[i] = PathIn(dir)
		})
	}
	wg.Wait()

	for i := range callers {
		if errs[i] != nil || paths[i] != paths[0] {
			t.Errorf("caller %d: %q, %v", i, paths[i], errs[i])
		}
	}
	assertOnlyProgram(t, paths[0])
}

func TestPathInReadOnlyFolder(t *testing.T) {
	requireProgram(t)
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("folder permissions do not stop this user from writing")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	if path, err := PathIn(dir); err == nil {
		t.Errorf("got %q, want an error", path)
	}
}

func TestPathInFailedRenameLeavesNoTemporaryFile(t *testing.T) {
	requireProgram(t)
	dir := t.TempDir()
	path := mustPathIn(t, dir)

	// A folder in the place of the program makes the rename fail everywhere.
	if err := os.Remove(path); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}

	if got, err := PathIn(dir); err == nil {
		t.Errorf("got %q, want an error", got)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("temporary files left behind: %v", entries)
	}
}

func TestPathInWithoutProgram(t *testing.T) {
	saved := packed
	packed = nil
	t.Cleanup(func() { packed = saved })

	_, err := PathIn(t.TempDir())
	want := "fagusbin: no Fagus program for " + runtime.GOOS + "/" + runtime.GOARCH
	if err == nil || err.Error() != want {
		t.Errorf("got %v, want %q", err, want)
	}
}

func TestPathWithoutCacheDir(t *testing.T) {
	// The variables os.UserCacheDir reads on the platforms with a program.
	for _, name := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		t.Setenv(name, "")
	}

	path, err := Path()
	if err == nil || !strings.Contains(err.Error(), "PathIn") {
		t.Errorf("got %q, %v, want an error that names PathIn", path, err)
	}
}

func TestProgramRuns(t *testing.T) {
	requireProgram(t)

	tests := []struct {
		name   string
		folder string
	}{
		{"plain folder", "cache"},
		{"folder with a space and non-ASCII letters", "\u00dcn\u00ef \u540d x"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := mustPathIn(t, filepath.Join(t.TempDir(), tc.folder))

			out, err := exec.Command(path, "--version").CombinedOutput()
			if err != nil {
				t.Fatalf("%s --version: %v: %s", path, err, out)
			}
			if want := "fagus " + Version; !strings.Contains(string(out), want) {
				t.Errorf("output %q does not contain %q", out, want)
			}
		})
	}
}

// TestPackedPrograms covers the programs of the platforms that are not built.
func TestPackedPrograms(t *testing.T) {
	tests := []struct {
		platform string
		sum      string
	}{
		{"darwin_arm64", sumDarwinARM64},
		{"darwin_amd64", sumDarwinAMD64},
		{"linux_arm64", sumLinuxARM64},
		{"linux_amd64", sumLinuxAMD64},
		{"windows_amd64", sumWindowsAMD64},
	}
	for _, tc := range tests {
		t.Run(tc.platform, func(t *testing.T) {
			f, err := os.Open(filepath.Join("bin", tc.platform+".gz"))
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			defer f.Close()
			zr, err := gzip.NewReader(f)
			if err != nil {
				t.Fatalf("NewReader: %v", err)
			}
			h := sha256.New()
			if _, err := io.Copy(h, zr); err != nil {
				t.Fatalf("Copy: %v", err)
			}
			if got := hex.EncodeToString(h.Sum(nil)); got != tc.sum {
				t.Errorf("SHA-256 = %s, want %s", got, tc.sum)
			}
		})
	}
}

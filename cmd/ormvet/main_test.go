package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if os.Getenv("ORMVET_TEST_TOOL") != "" {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func vet(t *testing.T, pkg string) (string, error) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(self, pkg)
	cmd.Env = append(os.Environ(), "ORMVET_TEST_TOOL=1")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestDropped(t *testing.T) {
	out, err := vet(t, "./testdata/dropped")
	if err == nil {
		t.Errorf("no error for a dropped step:\n%s", out)
	}
	var got, want []string
	for _, m := range regexp.MustCompile(`(\w+\.go):(\d+):\d+: the orm\.`).FindAllStringSubmatch(out, -1) {
		got = append(got, m[1]+":"+m[2])
	}
	files, err := filepath.Glob("testdata/dropped/*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(data), "\n") {
			if strings.HasSuffix(strings.TrimSpace(line), "// want") {
				want = append(want, filepath.Base(name)+":"+strconv.Itoa(i+1))
			}
		}
	}
	slices.Sort(got)
	slices.Sort(want)
	if got = slices.Compact(got); !slices.Equal(got, want) {
		t.Errorf("got %v\nwant %v\n%s", got, want, out)
	}
}

func TestClean(t *testing.T) {
	if out, err := vet(t, "./testdata/clean"); err != nil {
		t.Errorf("%v\n%s", err, out)
	}
}

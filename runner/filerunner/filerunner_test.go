package filerunner_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gosom/google-maps-scraper/runner"
	"github.com/gosom/google-maps-scraper/runner/filerunner"
	"github.com/stretchr/testify/require"
)

func TestNewRejectsResumeWithStdoutResults(t *testing.T) {
	t.Parallel()

	cfg := &runner.Config{
		RunMode:     runner.RunModeFile,
		InputFile:   "testdata/input.txt",
		ResultsFile: "stdout",
		Resume:      true,
	}

	_, err := filerunner.New(cfg)

	require.ErrorContains(t, err, "-resume requires -results to be a file path")
}

func TestNewRejectsInvalidStrictGridConfiguration(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		bbox string
		fast bool
		want string
	}{
		{"missing box", "", false, "-grid-strict requires -grid-bbox"},
		{"invalid box", "invalid", false, "invalid -grid-bbox"},
		{"invalid fast box", "invalid", true, "invalid -grid-bbox"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := filerunner.New(&runner.Config{
				RunMode: runner.RunModeFile, GridStrict: true, GridBBox: tc.bbox, FastMode: tc.fast,
			})
			require.ErrorContains(t, err, tc.want)
		})
	}
}

func TestNewRejectsResumeWithCustomWriter(t *testing.T) {
	t.Parallel()

	cfg := &runner.Config{
		RunMode:      runner.RunModeFile,
		InputFile:    "testdata/input.txt",
		ResultsFile:  "results.csv",
		CustomWriter: "/tmp:Writer",
		Resume:       true,
	}

	_, err := filerunner.New(cfg)

	require.ErrorContains(t, err, "-resume does not support custom writers")
}

func TestNewRejectsResumeWithLeadsDB(t *testing.T) {
	t.Parallel()

	cfg := &runner.Config{
		RunMode:       runner.RunModeFile,
		InputFile:     "testdata/input.txt",
		ResultsFile:   "results.csv",
		LeadsDBAPIKey: "key",
		Resume:        true,
	}

	_, err := filerunner.New(cfg)

	require.ErrorContains(t, err, "-resume does not support LeadsDB output")
}

func TestNewRejectsFastResumeWithoutSQLite(t *testing.T) {
	t.Parallel()

	cfg := &runner.Config{
		RunMode:     runner.RunModeFile,
		InputFile:   "testdata/input.txt",
		ResultsFile: "results.csv",
		Resume:      true,
		FastMode:    true,
	}

	_, err := filerunner.New(cfg)

	require.ErrorContains(t, err, "-resume with -fast-mode requires -sqlite")
}

func TestNewResumeOpensResultsFileForAppend(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	resultsPath := filepath.Join(dir, "results.jsonl")

	require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))

	existing := `{"input_id":"q1","link":"https://maps/place/existing"}` + "\n"

	require.NoError(t, os.WriteFile(resultsPath, []byte(existing), 0o600))

	cfg := testConfig(inputPath, resultsPath)
	cfg.Resume = true
	cfg.JSON = true

	r, err := filerunner.New(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, r.Close(t.Context())) })

	require.NoError(t, r.Close(t.Context()))

	f, err := os.OpenFile(resultsPath, os.O_WRONLY|os.O_APPEND, 0o600)
	require.NoError(t, err)
	_, err = f.WriteString("new\n")
	require.NoError(t, err)
	require.NoError(t, f.Close())

	got, err := os.ReadFile(resultsPath)
	require.NoError(t, err)
	require.Equal(t, existing+"new\n", string(got))
}

func TestNewWithOverwriteTruncatesResultsFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	resultsPath := filepath.Join(dir, "results.jsonl")

	require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))
	require.NoError(t, os.WriteFile(resultsPath, []byte("existing\n"), 0o600))

	cfg := testConfig(inputPath, resultsPath)
	cfg.Overwrite = true

	r, err := filerunner.New(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, r.Close(t.Context())) })

	require.NoError(t, r.Close(t.Context()))

	got, err := os.ReadFile(resultsPath)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestNewResumeRejectsSidecarWithoutResultsFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	resultsPath := filepath.Join(dir, "results.jsonl")

	require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))
	require.NoError(t, os.WriteFile(resultsPath+".resume.json", []byte(`{
  "version": 1,
  "completed_inputs": ["q1"]
}`), 0o600))

	cfg := testConfig(inputPath, resultsPath)
	cfg.Resume = true
	cfg.JSON = true

	_, err := filerunner.New(cfg)

	require.ErrorContains(t, err, "resume state exists but results file is missing")

	_, statErr := os.Stat(resultsPath)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func TestNewWithOverwriteInvalidatesExistingSidecar(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	resultsPath := filepath.Join(dir, "results.jsonl")
	statePath := resultsPath + ".resume.json"

	require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))
	require.NoError(t, os.WriteFile(resultsPath, []byte("existing\n"), 0o600))
	require.NoError(t, os.WriteFile(statePath, []byte(`{"version":1,"completed_inputs":["q1"]}`), 0o600))

	cfg := testConfig(inputPath, resultsPath)
	cfg.Overwrite = true

	r, err := filerunner.New(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, r.Close(t.Context())) })

	_, statErr := os.Stat(statePath)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func TestNewCreatesResultsFileExclusivelyWithPrivateMode(t *testing.T) {
	t.Parallel()

	for _, jsonOutput := range []bool{false, true} {
		dir := t.TempDir()
		inputPath := filepath.Join(dir, "input.txt")
		resultsPath := filepath.Join(dir, "results.out")

		require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))

		cfg := testConfig(inputPath, resultsPath)
		cfg.JSON = jsonOutput

		r, err := filerunner.New(cfg)
		require.NoError(t, err)
		require.NoError(t, r.Close(t.Context()))

		info, err := os.Stat(resultsPath)
		require.NoError(t, err)

		if runtime.GOOS != "windows" {
			require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
		}
	}
}

func TestNewRefusesExistingResultsFileAndKeepsResumeState(t *testing.T) {
	t.Parallel()

	for _, jsonOutput := range []bool{false, true} {
		dir := t.TempDir()
		inputPath := filepath.Join(dir, "input.txt")
		resultsPath := filepath.Join(dir, "results.out")
		statePath := resultsPath + ".resume.json"
		state := `{"version":1,"completed_inputs":["q1"]}`

		require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))
		require.NoError(t, os.WriteFile(resultsPath, []byte("existing\n"), 0o600))
		require.NoError(t, os.WriteFile(statePath, []byte(state), 0o600))

		cfg := testConfig(inputPath, resultsPath)
		cfg.JSON = jsonOutput

		_, err := filerunner.New(cfg)
		require.ErrorIs(t, err, fs.ErrExist)
		require.ErrorContains(t, err, "-overwrite")

		got, err := os.ReadFile(resultsPath)
		require.NoError(t, err)
		require.Equal(t, "existing\n", string(got))

		gotState, err := os.ReadFile(statePath)
		require.NoError(t, err)
		require.Equal(t, state, string(gotState))
	}
}

func TestNewRefusesSymlinkResultsPath(t *testing.T) {
	t.Parallel()

	if runtime.GOOS == "windows" {
		t.Skip("symlinks require extra privileges on Windows")
	}

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	targetPath := filepath.Join(dir, "target.csv")
	resultsPath := filepath.Join(dir, "results.csv")

	require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))
	require.NoError(t, os.Symlink(targetPath, resultsPath))

	_, err := filerunner.New(testConfig(inputPath, resultsPath))
	require.ErrorIs(t, err, fs.ErrExist)

	_, statErr := os.Stat(targetPath)
	require.ErrorIs(t, statErr, os.ErrNotExist)
}

func TestNewRejectsOverwriteWithResumeOrSQLite(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")
	resultsPath := filepath.Join(dir, "results.csv")
	statePath := resultsPath + ".resume.json"
	state := `{"version":1,"completed_inputs":["q1"]}`

	require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))
	require.NoError(t, os.WriteFile(resultsPath, []byte("existing\n"), 0o600))
	require.NoError(t, os.WriteFile(statePath, []byte(state), 0o600))

	for _, tc := range []struct {
		name   string
		resume bool
		sqlite bool
	}{
		{"resume", true, false},
		{"sqlite", false, true},
	} {
		cfg := testConfig(inputPath, resultsPath)
		cfg.Overwrite = true
		cfg.Resume = tc.resume
		cfg.SQLite = tc.sqlite

		_, err := filerunner.New(cfg)
		require.ErrorContains(t, err, "-overwrite", tc.name)
	}

	got, err := os.ReadFile(resultsPath)
	require.NoError(t, err)
	require.Equal(t, "existing\n", string(got))

	gotState, err := os.ReadFile(statePath)
	require.NoError(t, err)
	require.Equal(t, state, string(gotState))
}

func TestNewStdoutResultsStillWorks(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.txt")

	require.NoError(t, os.WriteFile(inputPath, []byte("coffee\n"), 0o600))

	r, err := filerunner.New(testConfig(inputPath, "stdout"))
	require.NoError(t, err)
	require.NoError(t, r.Close(t.Context()))
}

func testConfig(inputPath, resultsPath string) *runner.Config {
	return &runner.Config{
		RunMode:                  runner.RunModeFile,
		InputFile:                inputPath,
		ResultsFile:              resultsPath,
		Concurrency:              1,
		MaxDepth:                 1,
		LangCode:                 "en",
		Zoom:                     15,
		Radius:                   10000,
		ExitOnInactivityDuration: 0,
		MaxPagesPerBrowser:       1,
	}
}

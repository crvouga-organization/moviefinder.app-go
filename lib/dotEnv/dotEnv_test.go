package dotEnv

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadStopsAtModuleAndHonorsExplicitEnvironment(t *testing.T) {
	workspace := t.TempDir()
	project := filepath.Join(workspace, "project")
	workdir := filepath.Join(project, "app", "nested")
	if err := os.MkdirAll(workdir, 0700); err != nil {
		t.Fatal(err)
	}
	t.Chdir(workdir)
	write := func(dir, file, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const marker = "MOVIEFINDER_DOTENV_TEST_MARKER"
	t.Setenv(marker, "")
	if err := os.Unsetenv(marker); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DATABASE_URL", "disposable")
	t.Setenv("TMDB_API_READ_ACCESS_TOKEN", "")
	write(project, "go.mod", "module example.org/project\n")
	write(workspace, ".env", marker+"=unrelated\n")
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	if _, ok := os.LookupEnv(marker); ok {
		t.Error("loaded a file from outside the module")
	}

	write(project, ".env", marker+"=local\nDATABASE_URL=other\nTMDB_API_READ_ACCESS_TOKEN=other\n")
	if err := Load(); err != nil {
		t.Fatal(err)
	}
	if os.Getenv(marker) != "local" {
		t.Error("did not find the project file")
	}
	if os.Getenv("DATABASE_URL") != "disposable" || os.Getenv("TMDB_API_READ_ACCESS_TOKEN") != "" {
		t.Error("overrode explicit process settings")
	}
}

package gruby

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRailsProject(t *testing.T) {
	t.Chdir(t.TempDir())
	files := map[string]bool{
		"config.ru": true, "lib/helper.rb": true, "app/jobs/import_job.rb": true,
		"app/views/home/index.html.erb": true, "config/application.rb": true,
		"config/environments/production.rb": true, "config/database.yml": true,
		"config/locales/ja.yml": true, "db/schema.rb": true, "db/migrate/01_create.rb": true,
		"public/assets/.manifest.json": true, "public/assets/application.js": true,
		"public/assets/.sprockets-manifest-1234.json": true,
		".env": false, "config/master.key": false, "config/credentials.yml.enc": false,
		"config/credentials/production.key": false, "config/secrets.yml": false,
		"db/production.sqlite3": false, "storage/private.txt": false, "public/.private/sample.js": false,
		"app/views/private.pem": false, "log/development.log": false,
	}
	for file := range files {
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("# fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var out, diag bytes.Buffer
	if code := Run(t.Context(), []string{"rack", "build", "-rails", "-list"}, os.Stdin, &out, &diag); code != 0 {
		t.Fatal(diag.String())
	}
	for file, want := range files {
		if strings.Contains(out.String(), "\""+file+"\"") != want {
			t.Errorf("unexpected staging of %q", file)
		}
	}
	for _, mode := range []string{"build", "run"} {
		if code := Run(t.Context(), []string{"rack", mode, "-rails", "-root", "."}, os.Stdin, &out, &diag); code == 0 {
			t.Fatalf("%s accepted conflicting options", mode)
		}
	}
	if err := os.Symlink("../.env", "app/hidden.rb"); err == nil {
		if _, err := rackProject(t.Context(), "config.ru", true); err == nil {
			t.Error("staged symlink")
		}
	}
}

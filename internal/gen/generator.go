package gen

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed all:template/project
var templateFS embed.FS

var validProjectName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

var dependencies = []string{
	"alembic",
	"fastapi[standard]",
	"psycopg[binary]",
	"pwdlib[argon2]",
	"pydantic-settings",
	"pyjwt",
	"python-dotenv",
	"redis",
	"sqlalchemy",
	"structlog",
}

type projectData struct {
	name        string
	packageName string
	displayName string
	jwtSecret   string
}

func Generate(projectName string) error {
	data, err := newProjectData(projectName)
	if err != nil {
		return err
	}

	if _, err := exec.LookPath("uv"); err != nil {
		return fmt.Errorf("uv is required and was not found in PATH")
	}

	if _, err := os.Stat(projectName); err == nil {
		return fmt.Errorf("directory %q already exists", projectName)
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("check destination %q: %w", projectName, err)
	}

	fmt.Printf("creating %s with uv...\n", projectName)
	if err := run(
		"uv",
		"init",
		"--app",
		"--no-package",
		"--python",
		"3.13",
		"--author-from",
		"none",
		"--no-workspace",
		projectName,
	); err != nil {
		return fmt.Errorf("uv init: %w", err)
	}

	if err := os.Remove(filepath.Join(projectName, "main.py")); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove uv starter main.py: %w", err)
	}

	fmt.Println("writing FastAPI project...")
	if err := renderProject(data); err != nil {
		return err
	}

	if err := writeEnvironmentFiles(data); err != nil {
		return err
	}

	fmt.Println("adding Python dependencies...")
	args := append([]string{"add"}, dependencies...)
	if err := runInDir(projectName, "uv", args...); err != nil {
		return fmt.Errorf("uv add: %w", err)
	}

	fmt.Printf("\ndone!\n")
	fmt.Printf("  cd %s\n", projectName)
	fmt.Println("  podman-compose up -d --build")
	fmt.Println("  podman-compose logs -f app")

	return nil
}

func newProjectData(projectName string) (projectData, error) {
	if !validProjectName.MatchString(projectName) {
		return projectData{}, fmt.Errorf(
			"project name must start with a letter and contain only letters, digits, '-' or '_'",
		)
	}

	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return projectData{}, fmt.Errorf("generate JWT secret: %w", err)
	}

	packageName := strings.ToLower(strings.ReplaceAll(projectName, "-", "_"))

	return projectData{
		name:        projectName,
		packageName: packageName,
		displayName: makeDisplayName(projectName),
		jwtSecret:   hex.EncodeToString(secretBytes),
	}, nil
}

func makeDisplayName(projectName string) string {
	parts := strings.FieldsFunc(projectName, func(r rune) bool {
		return r == '-' || r == '_'
	})
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}
	return strings.Join(parts, " ")
}

func renderProject(data projectData) error {
	const templateRoot = "template/project"

	return fs.WalkDir(templateFS, templateRoot, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == templateRoot {
			return nil
		}

		relativePath, err := filepath.Rel(templateRoot, path)
		if err != nil {
			return fmt.Errorf("resolve template path %q: %w", path, err)
		}
		relativePath = replaceTemplateValues(relativePath, data)
		destination := filepath.Join(data.name, relativePath)

		if entry.IsDir() {
			if err := os.MkdirAll(destination, 0o755); err != nil {
				return fmt.Errorf("create directory %q: %w", destination, err)
			}
			return nil
		}

		content, err := templateFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read template %q: %w", path, err)
		}
		rendered := replaceTemplateValues(string(content), data)

		if err := os.WriteFile(destination, []byte(rendered), 0o644); err != nil {
			return fmt.Errorf("write %q: %w", destination, err)
		}
		return nil
	})
}

func replaceTemplateValues(value string, data projectData) string {
	return strings.NewReplacer(
		"LinkUp", data.displayName,
		"linkup", data.packageName,
	).Replace(value)
}

func writeEnvironmentFiles(data projectData) error {
	local := fmt.Sprintf(`DATABASE_URL=postgresql+psycopg://%[1]s:%[1]s@localhost:5432/%[1]s
REDIS_URL=redis://localhost:6379/0

JWT_SECRET=%[2]s
JWT_ALGORITHM=HS256
ACCESS_TOKEN_EXPIRE_MINUTES=30
REFRESH_TOKEN_EXPIRE_DAYS=30
REFRESH_COOKIE_SECURE=false

DEBUG=true
SQL_ECHO=false

POSTGRES_DB=%[1]s
POSTGRES_USER=%[1]s
POSTGRES_PASSWORD=%[1]s
`, data.packageName, data.jwtSecret)

	example := fmt.Sprintf(`DATABASE_URL=postgresql+psycopg://%[1]s:%[1]s@localhost:5432/%[1]s
REDIS_URL=redis://localhost:6379/0

JWT_SECRET=replace-with-a-random-secret
JWT_ALGORITHM=HS256
ACCESS_TOKEN_EXPIRE_MINUTES=30
REFRESH_TOKEN_EXPIRE_DAYS=30
REFRESH_COOKIE_SECURE=false

DEBUG=true
SQL_ECHO=false

POSTGRES_DB=%[1]s
POSTGRES_USER=%[1]s
POSTGRES_PASSWORD=%[1]s
`, data.packageName)

	files := map[string]struct {
		content string
		mode    os.FileMode
	}{
		".env":         {content: local, mode: 0o600},
		".env.example": {content: example, mode: 0o644},
	}
	for name, file := range files {
		path := filepath.Join(data.name, name)
		if err := os.WriteFile(path, []byte(file.content), file.mode); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	return nil
}

func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runInDir(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

package upload

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func writeMapping(t *testing.T, dir string) string {
	t.Helper()
	assert.NoError(t, os.MkdirAll(dir, 0755))
	file := filepath.Join(dir, "mapping.txt")
	assert.NoError(t, os.WriteFile(file, []byte("# mapping\n"), 0644))
	return file
}

func TestFindMappingDirectory_Standard(t *testing.T) {
	project := t.TempDir()
	writeMapping(t, filepath.Join(project, "app", "build", "outputs", "mapping", "release"))

	assert.Equal(t, filepath.Join(project, "app", "build", "outputs", "mapping"), findMappingDirectory(project, ""))
}

func TestFindMappingDirectory_Dexguard(t *testing.T) {
	project := t.TempDir()
	writeMapping(t, filepath.Join(project, "app", "build", "outputs", "dexguard", "mapping", "release"))

	assert.Equal(t, filepath.Join(project, "app", "build", "outputs", "dexguard", "mapping"), findMappingDirectory(project, ""))
}

func TestFindMappingDirectory_PrefersStandard(t *testing.T) {
	project := t.TempDir()
	writeMapping(t, filepath.Join(project, "app", "build", "outputs", "mapping", "release"))
	writeMapping(t, filepath.Join(project, "app", "build", "outputs", "dexguard", "mapping", "release"))

	assert.Equal(t, filepath.Join(project, "app", "build", "outputs", "mapping"), findMappingDirectory(project, ""))
}

func TestFindMappingDirectory_Missing(t *testing.T) {
	assert.Equal(t, "", findMappingDirectory(t.TempDir(), ""))
}

func TestFindMappingDirectory_DexguardApk(t *testing.T) {
	project := t.TempDir()
	writeMapping(t, filepath.Join(project, "app", "build", "outputs", "dexguard", "mapping", "apk", "release"))

	expected := filepath.Join(project, "app", "build", "outputs", "dexguard", "mapping", "apk")
	assert.Equal(t, expected, findMappingDirectory(project, ""))
	assert.Equal(t, expected, findMappingDirectory(project, "release"))
}

func TestFindMappingDirectory_DexguardBundle(t *testing.T) {
	project := t.TempDir()
	writeMapping(t, filepath.Join(project, "app", "build", "outputs", "dexguard", "mapping", "bundle", "release"))

	expected := filepath.Join(project, "app", "build", "outputs", "dexguard", "mapping", "bundle")
	assert.Equal(t, expected, findMappingDirectory(project, ""))
	assert.Equal(t, expected, findMappingDirectory(project, "release"))
}

func TestFindMappingDirectory_VariantSelectsCandidate(t *testing.T) {
	project := t.TempDir()
	dexguard := filepath.Join(project, "app", "build", "outputs", "dexguard", "mapping")
	writeMapping(t, filepath.Join(dexguard, "apk", "debug"))
	writeMapping(t, filepath.Join(dexguard, "bundle", "release"))

	assert.Equal(t, filepath.Join(dexguard, "bundle"), findMappingDirectory(project, "release"))
	assert.Equal(t, filepath.Join(dexguard, "apk"), findMappingDirectory(project, "debug"))
}

func TestFindMappingDirectory_VariantNotFoundFallsBack(t *testing.T) {
	project := t.TempDir()
	writeMapping(t, filepath.Join(project, "app", "build", "outputs", "mapping", "release"))

	assert.Equal(t, filepath.Join(project, "app", "build", "outputs", "mapping"), findMappingDirectory(project, "staging"))
}

func TestFindBuildDirectory(t *testing.T) {
	root := t.TempDir()
	buildDir := filepath.Join(root, "app", "build")

	cases := map[string][]string{
		"standard":     {"outputs", "mapping", "release"},
		"dexguard":     {"outputs", "dexguard", "mapping", "release"},
		"dexguard apk": {"outputs", "dexguard", "mapping", "apk", "release"},
		"dexguard aab": {"outputs", "dexguard", "mapping", "bundle", "release"},
	}

	for name, parts := range cases {
		t.Run(name, func(t *testing.T) {
			file := writeMapping(t, filepath.Join(append([]string{buildDir}, parts...)...))
			assert.Equal(t, buildDir, findBuildDirectory(file))
		})
	}
}

func TestFindBuildDirectory_NotInBuild(t *testing.T) {
	file := writeMapping(t, filepath.Join(t.TempDir(), "somewhere", "else"))
	assert.Equal(t, "", findBuildDirectory(file))
}

package aoc

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env.local")
	env := "# comment\n" +
		"AOC_T_NEW=op://vault/item/field\n" +
		"AOC_T_SET=from-file\n" +
		"export AOC_T_EXPORT = spaced value # trailing comment\n" +
		"AOC_T_IMMEDIATE := x\n" +
		"not a variable\n"
	if err := os.WriteFile(path, []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"AOC_T_NEW", "AOC_T_EXPORT", "AOC_T_IMMEDIATE"} {
		t.Setenv(k, "") // restored after the test
		_ = os.Unsetenv(k)
	}
	t.Setenv("AOC_T_SET", "from-env")

	LoadDotEnv(path)
	for k, want := range map[string]string{
		"AOC_T_NEW":       "op://vault/item/field",
		"AOC_T_SET":       "from-env", // an explicitly set variable wins
		"AOC_T_EXPORT":    "spaced value",
		"AOC_T_IMMEDIATE": "x",
	} {
		if got := os.Getenv(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	LoadDotEnv(filepath.Join(t.TempDir(), "missing")) // no panic, no error
}

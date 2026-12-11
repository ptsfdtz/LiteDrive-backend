package config

import "testing"

func TestLoadFromEnvRequiresExplicitJWTSecret(t *testing.T) {
	for name, value := range map[string]string{
		"missing":     "",
		"blank":       " \t ",
		"placeholder": " please_change_me ",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("JWT_SECRET", value)
			if cfg, err := LoadFromEnv(); cfg != nil || err == nil {
				t.Fatal("expected configuration to reject an unset or placeholder JWT secret")
			}
		})
	}
}

func TestLoadFromEnvRetainsConfiguredJWTSecret(t *testing.T) {
	const secret = "test-only-configured-secret"
	t.Setenv("JWT_SECRET", secret)
	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTSecret != secret {
		t.Fatal("explicit configuration was not preserved")
	}
}

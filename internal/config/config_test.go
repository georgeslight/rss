package config

import (
	"testing"
)

func TestSetUser(t *testing.T) {
	tests := []struct {
		name     string
		config   Config
		userName string
	}{
		{
			name:     "sets user on empty config",
			config:   Config{DbUrl: "https://testing.test"},
			userName: "testUser",
		},
		{
			name:     "overwrites existing user",
			config:   Config{DbUrl: "https://testing.test", CurrentUserName: "oldUser"},
			userName: "anotherUserName",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())

			if err := tc.config.SetUser(tc.userName); err != nil {
				t.Fatalf("SetUser(%q) returned error: %v", tc.userName, err)
			}

			if tc.config.CurrentUserName != tc.userName {
				t.Errorf("CurrentUserName = %q, want %q", tc.config.CurrentUserName, tc.userName)
			}

			got, err := Read()
			if err != nil {
				t.Fatalf("Read() returned error: %v", err)
			}
			if got.CurrentUserName != tc.userName {
				t.Errorf("Read().CurrentUserName = %q, want %q", got.CurrentUserName, tc.userName)
			}
			if got.DbUrl != tc.config.DbUrl {
				t.Errorf("Read().DbUrl = %q, want %q", got.DbUrl, tc.config.DbUrl)
			}
		})
	}
}

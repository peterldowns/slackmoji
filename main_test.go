package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveAddArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantName  string
		wantImage string
		wantErr   string
	}{
		{
			name:      "explicit name and image",
			args:      []string{"foo_bar-baz", "foo_bar-baz.jpg"},
			wantName:  "foo_bar-baz",
			wantImage: "foo_bar-baz.jpg",
		},
		{
			name:      "inferred name from filename",
			args:      []string{"foo_bar-baz.jpg"},
			wantName:  "foo_bar-baz",
			wantImage: "foo_bar-baz.jpg",
		},
		{
			name:      "inferred name from nested path",
			args:      []string{"./images/sub/party-parrot.gif"},
			wantName:  "party-parrot",
			wantImage: "./images/sub/party-parrot.gif",
		},
		{
			name:      "inferred name from filename without extension",
			args:      []string{"foo_bar-baz"},
			wantName:  "foo_bar-baz",
			wantImage: "foo_bar-baz",
		},
		{
			name:      "explicit name with surrounding colons",
			args:      []string{":foo_bar-baz:", "foo_bar-baz.jpg"},
			wantName:  "foo_bar-baz",
			wantImage: "foo_bar-baz.jpg",
		},
		{
			name:      "explicit name with leading colon only",
			args:      []string{":foo_bar-baz", "foo_bar-baz.jpg"},
			wantName:  "foo_bar-baz",
			wantImage: "foo_bar-baz.jpg",
		},
		{
			name:      "explicit name with trailing colon only",
			args:      []string{"foo_bar-baz:", "foo_bar-baz.jpg"},
			wantName:  "foo_bar-baz",
			wantImage: "foo_bar-baz.jpg",
		},
		{
			name:      "explicit name with multiple surrounding colons",
			args:      []string{"::foo_bar-baz::", "foo_bar-baz.jpg"},
			wantName:  "foo_bar-baz",
			wantImage: "foo_bar-baz.jpg",
		},
		{
			name:      "inferred name with surrounding colons in filename",
			args:      []string{":foo_bar-baz:.jpg"},
			wantName:  "foo_bar-baz",
			wantImage: ":foo_bar-baz:.jpg",
		},
		{
			name:    "colon inside name rejected",
			args:    []string{"foo:bar", "foo.jpg"},
			wantErr: "emoji name must be 1-79 lowercase letters, numbers, hyphens, or underscores",
		},
		{
			name:    "only colons rejected",
			args:    []string{"::", "foo.jpg"},
			wantErr: "emoji name must be 1-79 lowercase letters, numbers, hyphens, or underscores",
		},
		{
			name:    "uppercase inferred name rejected",
			args:    []string{"Foo_Bar.jpg"},
			wantErr: "emoji name must be 1-79 lowercase letters, numbers, hyphens, or underscores",
		},
		{
			name:    "dotfile filename rejected",
			args:    []string{".jpg"},
			wantErr: "emoji name must be 1-79 lowercase letters, numbers, hyphens, or underscores",
		},
		{
			name:    "multiple dots in inferred filename rejected",
			args:    []string{"foo.bar.jpg"},
			wantErr: "emoji name must be 1-79 lowercase letters, numbers, hyphens, or underscores",
		},
		{
			name:    "no args rejected",
			args:    nil,
			wantErr: "accepts between 1 and 2 arg(s)",
		},
		{
			name:    "too many args rejected",
			args:    []string{"a", "b", "c"},
			wantErr: "accepts between 1 and 2 arg(s)",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotName, gotImage, err := resolveAddArgs(tc.args)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil (%q, %q)", tc.wantErr, gotName, gotImage)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotName != tc.wantName || gotImage != tc.wantImage {
				t.Fatalf("resolveAddArgs(%q) = (%q, %q), want (%q, %q)", tc.args, gotName, gotImage, tc.wantName, tc.wantImage)
			}
		})
	}
}

func TestAddCommandArgValidation(t *testing.T) {
	missingFile := filepath.Join(t.TempDir(), "foo_bar-baz.jpg")

	t.Run("one arg infers name and checks image existence", func(t *testing.T) {
		cmd := newRootCommand()
		cmd.SetArgs([]string{"add", missingFile})
		err := cmd.Execute()
		if err == nil || err.Error() != "image not found: "+missingFile {
			t.Fatalf("expected image not found error for %q, got %v", missingFile, err)
		}
	})

	t.Run("two args trims colons and checks image existence", func(t *testing.T) {
		cmd := newRootCommand()
		cmd.SetArgs([]string{"add", ":foo_bar-baz:", missingFile})
		err := cmd.Execute()
		if err == nil || err.Error() != "image not found: "+missingFile {
			t.Fatalf("expected image not found error for %q, got %v", missingFile, err)
		}
	})

	t.Run("zero args fails cobra range check", func(t *testing.T) {
		cmd := newRootCommand()
		cmd.SetArgs([]string{"add"})
		if err := cmd.Execute(); err == nil {
			t.Fatal("expected error for 0 args")
		}
	})

	t.Run("three args fails cobra range check", func(t *testing.T) {
		cmd := newRootCommand()
		cmd.SetArgs([]string{"add", "a", "b", "c"})
		if err := cmd.Execute(); err == nil {
			t.Fatal("expected error for 3 args")
		}
	})
}

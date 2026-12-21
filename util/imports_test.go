package util

import (
	"testing"
)

func Test_imports_Get(t *testing.T) {
	tests := []struct {
		name  string   // name of test
		paths []string // paths to preload into Imports
		path  string   // path to test
		want  string   // expected alias
	}{
		{
			// We get a single package as-is
			name: "strings",
			path: "strings",
			want: "strings",
		},
		{
			// We already have the same package, so should get the same back
			name:  "strings twice",
			paths: []string{"strings"},
			path:  "strings",
			want:  "strings",
		},
		{
			// A package that's not part of the standard library
			name:  "cobra",
			paths: []string{"strings"},
			path:  "github.com/spf13/cobra",
			want:  "cobra",
		},
		{
			// A package whose name is a go keyword
			name:  "go keyword",
			paths: []string{"strings"},
			path:  "github.com/another/unknown/if",
			want:  "if1",
		},
		{
			// A package whose name is a go builtin
			name:  "go builtin",
			paths: []string{"strings"},
			path:  "github.com/another/unknown/make",
			want:  "make1",
		},
		{
			// A path which has a version in it
			name:  "versioned",
			paths: []string{"strings"},
			path:  "gopkg.in/yaml.v3",
			want:  "yaml",
		},
		{
			// A path which has a version in it, ensure we get the same one on second call
			name:  "versioned twice",
			paths: []string{"strings", "gopkg.in/yaml.v3"},
			path:  "gopkg.in/yaml.v3",
			want:  "yaml",
		},
		{
			// We have 2 versions, so expect the second one declared is yaml1
			name:  "versioned 2-3",
			paths: []string{"strings", "gopkg.in/yaml.v2"},
			path:  "gopkg.in/yaml.v3",
			want:  "yaml1",
		},
		{
			// We have 2 versions, test if they were declared the other way around
			name:  "versioned 3-2",
			paths: []string{"strings", "gopkg.in/yaml.v3"},
			path:  "gopkg.in/yaml.v2",
			want:  "yaml1",
		},
		{
			// We have 2 versions, test selecting the first one again gets the original alias
			name:  "versioned 3-2-3",
			paths: []string{"strings", "gopkg.in/yaml.v3", "gopkg.in/yaml.v3"},
			path:  "gopkg.in/yaml.v3",
			want:  "yaml",
		},

		//"gopkg.in/yaml.v2"
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = ForType("dummy", func() error {
				newImports()

				i := GetImports()

				for _, path := range tt.paths {
					_ = i.Get(path)
				}

				if got := i.Get(tt.path); got != tt.want {
					t.Errorf("Get() got %q, expected %q", got, tt.want)
				}

				return nil
			})
		})
	}
}

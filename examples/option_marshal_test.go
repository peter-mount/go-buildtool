package examples

import (
	"encoding/json"
	"github.com/aymanbagabas/go-udiff"
	"gopkg.in/yaml.v3"
	"reflect"
	"testing"
)

func TestOption_MarshalText(t *testing.T) {
	tests := []struct {
		name    string
		option  Option
		want    string
		wantErr bool
	}{
		{
			name:   "IncludeTimestamp",
			option: IncludeTimestamp,
			want:   "IncludeTimestamp",
		},
		{
			name:   "IncludeTimestamp InlineLineNumbers",
			option: IncludeTimestamp | InlineLineNumbers,
			want:   "IncludeTimestamp,InlineLineNumbers",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := tt.option.MarshalText()
			if (err != nil) != tt.wantErr {
				t.Errorf("MarshalText() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got := string(b); got != tt.want {
				t.Errorf("MarshalText()\n%s",
					udiff.Unified("got", "want", got, tt.want))
			}
		})
	}
}

func TestOption_MarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		option  Option
		want    string
		wantErr bool
	}{
		{
			name:   "IncludeTimestamp",
			option: IncludeTimestamp,
			want:   `{"myOption":"IncludeTimestamp"}`,
		},
		{
			name:   "IncludeTimestamp InlineLineNumbers",
			option: IncludeTimestamp | InlineLineNumbers,
			want:   `{"myOption":["IncludeTimestamp","InlineLineNumbers"]}`,
		},
		{
			name:   "Invalid",
			option: Option(0),
			want:   `{"myOption":null}`,
		},
	}
	type obj struct {
		MyOption Option `json:"myOption"`
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := &obj{MyOption: tt.option}

			b, err := json.Marshal(o)
			if (err != nil) != tt.wantErr {
				t.Errorf("MarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got := string(b); got != tt.want {
				t.Errorf("MarshalJSON()\n%s",
					udiff.Unified("got", "want", got, tt.want))
			}
		})
	}
}

func TestOption_MarshalYAML(t *testing.T) {
	tests := []struct {
		name    string
		option  Option
		want    string
		wantErr bool
	}{
		{
			name:   "IncludeTimestamp",
			option: IncludeTimestamp,
			want:   "myOption: IncludeTimestamp\n",
		},
		{
			name:   "IncludeTimestamp InlineLineNumbers",
			option: IncludeTimestamp | InlineLineNumbers,
			want: "myOption:\n" +
				"    - IncludeTimestamp\n" +
				"    - InlineLineNumbers\n",
		},
		{
			name:   "Invalid",
			option: Option(0),
			want:   "myOption: null\n",
		},
	}
	type obj struct {
		MyOption Option `yaml:"myOption"`
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := &obj{MyOption: tt.option}

			b, err := yaml.Marshal(o)
			if (err != nil) != tt.wantErr {
				t.Errorf("MarshalYAML() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got := string(b); got != tt.want {
				t.Errorf("MarshalYAML()\n%s",
					udiff.Unified("got", "want", got, tt.want))
			}
		})
	}
}

func TestOption_UnmarshalJSON(t *testing.T) {
	type obj struct {
		MyOption *Option `json:"myOption"`
	}
	tests := []struct {
		name    string
		src     string
		want    Option
		wantErr bool
	}{
		{
			name: "IncludeTimestamp",
			src:  `{"myOption": "IncludeTimestamp"}`,
			want: IncludeTimestamp,
		},
		{
			name: "IncludeTimestamp|InlineLineNumbers",
			src:  `{"myOption": ["IncludeTimestamp","InlineLineNumbers"]}`,
			want: IncludeTimestamp | InlineLineNumbers,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var o obj
			if err := json.Unmarshal([]byte(tt.src), &o); (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := *o.MyOption; got != tt.want {
				t.Errorf("UnmarshalJSON() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOption_UnmarshalText(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    Option
		wantErr bool
	}{
		{
			name: "IncludeTimestamp",
			src:  "IncludeTimestamp",
			want: IncludeTimestamp,
		},
		{
			name: "IncludeTimestamp|InlineLineNumbers",
			src:  "IncludeTimestamp|InlineLineNumbers",
			want: IncludeTimestamp | InlineLineNumbers,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opt Option
			got := &opt

			if err := got.UnmarshalText([]byte(tt.src)); (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalText() error = %v, wantErr %v", err, tt.wantErr)
			}

			if opt != tt.want {
				t.Errorf("UnmarshalText() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOption_UnmarshalYAML(t *testing.T) {
	type args struct {
		node *yaml.Node
	}
	tests := []struct {
		name    string
		a       Option
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.a.UnmarshalYAML(tt.args.node); (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalYAML() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func Test__Option_goBuildTool_decode_f(t *testing.T) {
	type args struct {
		b []byte
	}
	tests := []struct {
		name  string
		args  args
		want  Option
		want1 bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := _Option_goBuildTool_decode_f(tt.args.b)
			if got != tt.want {
				t.Errorf("_Option_goBuildTool_decode_f() got = %v, want %v", got, tt.want)
			}
			if got1 != tt.want1 {
				t.Errorf("_Option_goBuildTool_decode_f() got1 = %v, want %v", got1, tt.want1)
			}
		})
	}
}

func Test__Option_goBuildTool_encode_f(t *testing.T) {
	type args struct {
		s *Option
	}
	tests := []struct {
		name string
		args args
		want []byte
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := _Option_goBuildTool_encode_f(tt.args.s); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("_Option_goBuildTool_encode_f() = %v, want %v", got, tt.want)
			}
		})
	}
}

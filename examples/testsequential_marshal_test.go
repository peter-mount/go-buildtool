package examples

import (
	"encoding/json"
	"encoding/xml"
	"github.com/aymanbagabas/go-udiff"
	"gopkg.in/yaml.v3"
	"testing"
)

func TestSequential_MarshalText(t *testing.T) {
	tests := []struct {
		name    string
		option  TestSequential
		want    string
		wantErr bool
	}{
		{
			name:   "Whitespace",
			option: Whitespace,
			want:   "Whitespace",
		},
		{
			name:   "GoType",
			option: GoType,
			want:   "GoType",
		},
		{
			name:   "invalid",
			option: 255, // max of uint8
			want:   "",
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

func TestSequential_MarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		option  TestSequential
		want    string
		wantErr bool
	}{
		{
			name:   "Whitespace",
			option: Whitespace,
			want:   `{"myOption":"Whitespace"}`,
		},
		{
			name:   "String",
			option: String,
			want:   `{"myOption":"String"}`,
		},
		{
			name:   "Invalid",
			option: TestSequential(255),
			want:   `{"myOption":null}`,
		},
	}
	type obj struct {
		MyOption TestSequential `json:"myOption"`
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

func TestSequential_MarshalXML(t *testing.T) {
	tests := []struct {
		name    string
		option  TestSequential
		want    string
		wantErr bool
	}{
		{
			name:   "Whitespace",
			option: Whitespace,
			want:   "<obj><myOption>Whitespace</myOption></obj>",
		},
		{
			name:   "String",
			option: String,
			want:   "<obj><myOption>String</myOption></obj>",
		},
		{
			name:   "Invalid",
			option: TestSequential(0),
			want:   "<obj></obj>",
		},
	}
	type obj struct {
		MyOption TestSequential `xml:"myOption"`
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := &obj{MyOption: tt.option}

			b, err := xml.Marshal(o)
			if (err != nil) != tt.wantErr {
				t.Errorf("MarshalXML() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got := string(b); got != tt.want {
				t.Errorf("MarshalXML()\n%s",
					udiff.Unified("got", "want", got, tt.want))
			}
		})
	}
}

func TestSequential_MarshalYAML(t *testing.T) {
	tests := []struct {
		name    string
		option  TestSequential
		want    string
		wantErr bool
	}{
		{
			name:   "Whitespace",
			option: Whitespace,
			want:   "myOption: Whitespace\n",
		},
		{
			name:   "String",
			option: String,
			want:   "myOption: String\n",
		},
		{
			name:   "Invalid",
			option: TestSequential(0),
			want:   "myOption: \"\"\n",
		},
	}
	type obj struct {
		MyOption TestSequential `yaml:"myOption"`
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

func TestSequential_UnmarshalJSON(t *testing.T) {
	type obj struct {
		MyOption *TestSequential `json:"myOption"`
	}
	tests := []struct {
		name    string
		src     string
		want    TestSequential
		wantErr bool
	}{
		{
			name: "Whitespace",
			src:  `{"myOption": "Whitespace"}`,
			want: Whitespace,
		},
		{
			name: "String",
			src:  `{"myOption": "String"}`,
			want: String,
		},
		{
			name: "invalid",
			src:  `{"myOption": "Does not exist"}`,
			want: invalidTokenKind,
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

func TestSequential_UnmarshalText(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    TestSequential
		wantErr bool
	}{
		{
			name: "Whitespace",
			src:  "Whitespace",
			want: Whitespace,
		},
		{
			name: "String",
			src:  "String",
			want: String,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var opt TestSequential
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

func TestSequential_UnmarshalYAML(t *testing.T) {
	type obj struct {
		MyOption *TestSequential `yaml:"myOption"`
	}
	tests := []struct {
		name    string
		src     string
		want    TestSequential
		wantErr bool
	}{
		{
			name: "Whitespace",
			src:  "myOption: Whitespace",
			want: Whitespace,
		},
		{
			name: "String",
			src:  "myOption: String",
			want: String,
		},
		{
			name: "invalid",
			src:  "myOption: invalid value",
			want: invalidTokenKind,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var o obj
			if err := yaml.Unmarshal([]byte(tt.src), &o); (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := *o.MyOption; got != tt.want {
				//t.Errorf("UnmarshalYAML() got = %v, want %v", got, tt.want)
			}
		})
	}
}

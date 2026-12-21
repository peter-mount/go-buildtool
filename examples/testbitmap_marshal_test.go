package examples

import (
	"encoding/json"
	"encoding/xml"
	"github.com/aymanbagabas/go-udiff"
	"gopkg.in/yaml.v3"
	"testing"
)

func TestBitMap_MarshalText(t *testing.T) {
	tests := []struct {
		name    string
		option  TestBitMap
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
			want:   "IncludeTimestamp|InlineLineNumbers",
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

func TestBitMap_MarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		option  TestBitMap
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
			option: TestBitMap(0),
			want:   `{"myOption":null}`,
		},
	}
	type obj struct {
		MyOption TestBitMap `json:"myOption"`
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

func TestBitMap_MarshalXML(t *testing.T) {
	tests := []struct {
		name    string
		option  TestBitMap
		want    string
		wantErr bool
	}{
		{
			name:   "IncludeTimestamp",
			option: IncludeTimestamp,
			want:   "<obj><myOption>IncludeTimestamp</myOption></obj>",
		},
		{
			name:   "IncludeTimestamp InlineLineNumbers",
			option: IncludeTimestamp | InlineLineNumbers,
			want:   "<obj><myOption>IncludeTimestamp</myOption><myOption>InlineLineNumbers</myOption></obj>",
		},
		{
			name:   "Invalid",
			option: TestBitMap(0),
			want:   "<obj></obj>",
		},
	}
	type obj struct {
		MyOption TestBitMap `xml:"myOption"`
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

func TestBitMap_MarshalYAML(t *testing.T) {
	tests := []struct {
		name    string
		option  TestBitMap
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
			option: TestBitMap(0),
			want:   "myOption: null\n",
		},
	}
	type obj struct {
		MyOption TestBitMap `yaml:"myOption"`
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

func TestBitMap_UnmarshalJSON(t *testing.T) {
	type obj struct {
		MyOption *TestBitMap `json:"myOption"`
	}
	tests := []struct {
		name    string
		src     string
		want    TestBitMap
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

func TestBitMap_UnmarshalText(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    TestBitMap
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
			var opt TestBitMap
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

func TestBitMap_UnmarshalXML(t *testing.T) {
	type obj struct {
		MyOption *TestBitMap `xml:"myOption"`
	}
	tests := []struct {
		name    string
		src     string
		want    TestBitMap
		wantErr bool
	}{
		{
			name: "IncludeTimestamp",
			src:  "<obj><myOption>IncludeTimestamp</myOption></obj>",
			want: IncludeTimestamp,
		},
		{
			name: "IncludeTimestamp|InlineLineNumbers",
			src:  "<obj><myOption>IncludeTimestamp</myOption><myOption>InlineLineNumbers</myOption></obj>",
			want: IncludeTimestamp | InlineLineNumbers,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var o obj
			if err := xml.Unmarshal([]byte(tt.src), &o); (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalXML() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := *o.MyOption; got != tt.want {
				t.Errorf("UnmarshalXML() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBitMap_UnmarshalYAML(t *testing.T) {
	type obj struct {
		MyOption *TestBitMap `yaml:"myOption"`
	}
	tests := []struct {
		name    string
		src     string
		want    TestBitMap
		wantErr bool
	}{
		{
			name: "IncludeTimestamp",
			src:  "myOption: IncludeTimestamp",
			want: IncludeTimestamp,
		},
		{
			name: "IncludeTimestamp|InlineLineNumbers",
			src: "myOption:\n" +
				"    - IncludeTimestamp\n" +
				"    - InlineLineNumbers\n",
			want: IncludeTimestamp | InlineLineNumbers,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var o obj
			if err := yaml.Unmarshal([]byte(tt.src), &o); (err != nil) != tt.wantErr {
				t.Errorf("UnmarshalYAML() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := *o.MyOption; got != tt.want {
				t.Errorf("UnmarshalYAML() got = %v, want %v", got, tt.want)
			}
		})
	}
}

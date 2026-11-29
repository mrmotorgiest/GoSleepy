package include

import "testing"

func TestClassifyFile(t *testing.T) {
	tests := []struct {
		path string
		want FileType
	}{
		{"settings.gsc", ConfigFile},
		{"packages/audio.gsc.package", PackageFile},
		{"theme.style", StyleFile},
		{"notes.comment", CommentFile},
		{"image.png", UnknownFile},
	}

	for _, test := range tests {
		if got := ClassifyFile(test.path); got != test.want {
			t.Errorf("ClassifyFile(%q) = %v, want %v", test.path, got, test.want)
		}
		wantSkip := test.want == StyleFile || test.want == CommentFile || test.want == UnknownFile
		if got := ShouldSkipFile(test.path); got != wantSkip {
			t.Errorf("ShouldSkipFile(%q) = %v, want %v", test.path, got, wantSkip)
		}
	}
}

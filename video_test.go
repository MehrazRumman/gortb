package gortb

import (
	"errors"
	"testing"
)

func TestVideoValidate(t *testing.T) {
	tests := []struct {
		name    string
		video   *Video
		wantErr error
	}{
		{
			name:  "valid video with dimensions",
			video: &Video{MIMEs: []string{"video/mp4"}, W: 640, H: 480},
		},
		{
			name:  "dimensions are optional",
			video: &Video{MIMEs: []string{"video/mp4"}},
		},
		{
			name:    "missing mimes",
			video:   &Video{W: 640, H: 480},
			wantErr: ErrMissingMIMEsVideo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.video.Validate(); !errors.Is(err, tt.wantErr) {
				t.Errorf("Video.Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

//go:build windows

package main

import "testing"

func TestFitWindowSize(t *testing.T) {
	tests := []struct {
		name                             string
		prefW, prefH, minW, minH         int
		workW, workH                     int
		wantW, wantH, wantMinW, wantMinH int
	}{
		{
			name:     "large screen keeps preferred size",
			prefW:    1500,
			prefH:    940,
			minW:     1100,
			minH:     720,
			workW:    1920,
			workH:    1032,
			wantW:    1500,
			wantH:    940,
			wantMinW: 1100,
			wantMinH: 720,
		},
		{
			name:     "full HD at 150 percent scaling fits work area",
			prefW:    1500,
			prefH:    940,
			minW:     1100,
			minH:     720,
			workW:    1280,
			workH:    680,
			wantW:    1232,
			wantH:    632,
			wantMinW: 1100,
			wantMinH: 632,
		},
		{
			name:     "small screen shrinks minimum sizes too",
			prefW:    1500,
			prefH:    940,
			minW:     1100,
			minH:     720,
			workW:    1000,
			workH:    560,
			wantW:    952,
			wantH:    512,
			wantMinW: 952,
			wantMinH: 512,
		},
		{
			name:     "unknown work area keeps preferred size",
			prefW:    1500,
			prefH:    940,
			minW:     1100,
			minH:     720,
			workW:    0,
			workH:    0,
			wantW:    1500,
			wantH:    940,
			wantMinW: 1100,
			wantMinH: 720,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, h, minW, minH := fitWindowSize(tt.prefW, tt.prefH, tt.minW, tt.minH, tt.workW, tt.workH)
			if w != tt.wantW || h != tt.wantH || minW != tt.wantMinW || minH != tt.wantMinH {
				t.Fatalf("fitWindowSize() = (%d, %d, %d, %d), want (%d, %d, %d, %d)",
					w, h, minW, minH, tt.wantW, tt.wantH, tt.wantMinW, tt.wantMinH)
			}
		})
	}
}

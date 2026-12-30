package desktop

import "testing"

func TestFit(t *testing.T) {
	for _, test := range [][4]int{{1920, 1080, 1280, 860}, {1366, 768, 1280, 704}, {1280, 720, 1280, 656}, {1024, 768, 1024, 704}} {
		if width, height := fit(test[0], test[1]); width != test[2] || height != test[3] {
			t.Error(test, width, height)
		}
	}
}

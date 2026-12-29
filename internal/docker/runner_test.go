package docker

import (
	"os"
	"testing"

	"localops/internal/lab"
)

func TestLocalLabs(t *testing.T) {
	if os.Getenv("LOCALOPS_TEST_DOCKER") != "1" {
		t.Skip("set LOCALOPS_TEST_DOCKER=1 to test Docker")
	}
	labs, err := lab.Load("../../labs")
	if err != nil {
		t.Fatal(err)
	}
	for key, exercise := range labs {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			if err := Validate(t.Context(), key, exercise); err != nil {
				t.Fatal(err)
			}
		})
	}
}

package update

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	version, server := Version, Server
	defer func() { Version, Server = version, server }()
	status, body := http.StatusOK, ""
	asked := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	defer s.Close()
	Server = s.URL
	const page = "https://example.com/tag/v1.10.0"
	answer := func(version, link string) string {
		return fmt.Sprintf(`{"version":%q,"page":%q,"files":{%q:%q}}`, version, page, system(false), link)
	}

	body = answer("1.10.0", "https://example.com/localops_1.10.0.zip")
	for mine, want := range map[string]string{"1.9.3": "1.10.0", "0.0.7": "1.10.0", "1.10.0": "", "1.10.1": "", "2.0.0": "", "dev": ""} {
		Version = mine
		offer, err := Check(t.Context(), false)
		if err != nil || offer.Version != want {
			t.Error(mine, offer, err)
		}
		if want != "" && offer.Link != "https://example.com/localops_1.10.0.zip" {
			t.Error(offer)
		}
	}
	asked, Version = 0, ""
	if offer, err := Check(t.Context(), false); err != nil || offer != (Offer{}) || asked != 0 {
		t.Error("a copy built from source asked for updates", offer, err)
	}

	Version = "1.0.0"
	for _, link := range []string{"", "http://example.com/a.zip", "https://example.com/a.zip;reboot", "https://example.com/$(reboot)", "https://example.com/a b"} {
		body = answer("1.10.0", link)
		if offer, err := Check(t.Context(), false); err != nil || offer.Link != page || offer.Command != "" {
			t.Error(link, offer, err)
		}
	}
	body = strings.Replace(answer("1.10.0", ""), page, "file:///etc/passwd", 1)
	if offer, err := Check(t.Context(), false); err == nil || offer != (Offer{}) {
		t.Error("offered an unsafe page", offer)
	}
	body = answer("1.10.0; reboot", "https://example.com/a.zip")
	if offer, err := Check(t.Context(), false); err != nil || offer != (Offer{}) {
		t.Error("offered a broken version", offer, err)
	}
	status = http.StatusNotFound
	if offer, err := Check(t.Context(), false); err != nil || offer != (Offer{}) {
		t.Error(offer, err)
	}
	status = http.StatusServiceUnavailable
	if _, err := Check(t.Context(), false); err == nil {
		t.Error("a failed check looked fine")
	}
}

func TestCommand(t *testing.T) {
	const link = "https://example.com/v1/localops_1.0.0_amd64.deb"
	for kind, want := range map[string]string{
		"deb/amd64":     "wget " + link + " && sudo apt install ./localops_1.0.0_amd64.deb",
		"arch/amd64":    "curl -fLO " + link + " && sudo pacman -U ./localops_1.0.0_amd64.deb",
		"windows/amd64": "", "mac": "", "linux/arm64": "",
	} {
		if got := command(kind, link); got != want {
			t.Error(kind, got)
		}
	}
}

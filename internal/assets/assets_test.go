package assets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
)

type manifest struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	ShortName       string `json:"short_name"`
	StartURL        string `json:"start_url"`
	Scope           string `json:"scope"`
	Display         string `json:"display"`
	BackgroundColor string `json:"background_color"`
	ThemeColor      string `json:"theme_color"`
	Icons           []struct {
		Src     string `json:"src"`
		Sizes   string `json:"sizes"`
		Type    string `json:"type"`
		Purpose string `json:"purpose"`
	} `json:"icons"`
}

func readManifest(t *testing.T) manifest {
	t.Helper()
	data, err := files.ReadFile("files/manifest.webmanifest")
	if err != nil {
		t.Fatal(err)
	}
	var m manifest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("manifest is not valid JSON: %v", err)
	}
	return m
}

// Chrome on Android offers "Install app" only for a manifest it can fetch
// without cookies, with a name, a start URL in scope, standalone display, and
// 192 and 512 pixel icons. Without one it adds a shortcut that opens with a
// title bar.
func TestManifestIsInstallable(t *testing.T) {
	if !IsPublicPath("/manifest.webmanifest") {
		t.Fatal("the manifest must be public: Chrome fetches it without cookies")
	}
	m := readManifest(t)
	if m.Name == "" || m.ShortName == "" {
		t.Error("manifest needs name and short_name")
	}
	if m.Display != "standalone" {
		t.Errorf("display = %q, want standalone", m.Display)
	}
	if m.StartURL != "/" || m.Scope != "/" || m.ID != "/" {
		t.Errorf("start_url %q, scope %q, id %q, want all /", m.StartURL, m.Scope, m.ID)
	}
	for _, c := range []string{m.BackgroundColor, m.ThemeColor} {
		if len(c) != 7 || c[0] != '#' {
			t.Errorf("colour %q is not #rrggbb", c)
		}
	}

	have := map[string]bool{}
	for _, icon := range m.Icons {
		have[icon.Purpose+" "+icon.Sizes] = true
	}
	for _, want := range []string{"any 192x192", "any 512x512", "maskable 192x192", "maskable 512x512"} {
		if !have[want] {
			t.Errorf("manifest has no %s icon", want)
		}
	}
}

// Every icon the manifest names is served without a sign-in, with the type it
// declares, at the size it declares. A maskable icon keeps the logo inside the
// centre circle of radius 40%, the part every Android launcher mask keeps.
func TestManifestIconsMatchWhatIsServed(t *testing.T) {
	for _, icon := range readManifest(t).Icons {
		t.Run(icon.Src, func(t *testing.T) {
			if !IsPublicPath(icon.Src) {
				t.Fatalf("%s is not public", icon.Src)
			}
			a := routes[icon.Src]
			if a.contentType != icon.Type {
				t.Errorf("served as %s, manifest says %s", a.contentType, icon.Type)
			}
			f, err := files.Open(a.path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			img, err := png.Decode(f)
			if err != nil {
				t.Fatalf("not a PNG: %v", err)
			}
			b := img.Bounds()
			if got := fmt.Sprintf("%dx%d", b.Dx(), b.Dy()); got != icon.Sizes {
				t.Errorf("image is %s, manifest says %s", got, icon.Sizes)
			}
			if icon.Purpose != "maskable" {
				return
			}
			bg := img.At(b.Min.X, b.Min.Y)
			br, bgG, bb, _ := bg.RGBA()
			c := float64(b.Dx()-1) / 2
			for y := b.Min.Y; y < b.Max.Y; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if math.Hypot(float64(x)-c, float64(y)-c) <= 0.4*float64(b.Dx()) {
						continue
					}
					r, g, bl, _ := img.At(x, y).RGBA()
					if r != br || g != bgG || bl != bb {
						t.Fatalf("logo pixel at %d,%d is outside the safe circle", x, y)
					}
				}
			}
		})
	}
}

func TestHandlerServesManifestType(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/manifest.webmanifest", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/manifest+json" {
		t.Errorf("Content-Type = %q", got)
	}
	var m manifest
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("served body is not JSON: %v", err)
	}
	if m.Display != "standalone" {
		t.Errorf("served manifest has display %q, want standalone", m.Display)
	}
}

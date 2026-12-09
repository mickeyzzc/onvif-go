// Package hygiene_test also holds the conformance-vector guards: the
// shared ONVIF vectors under conformance/ must be well-formed, and the
// normalization whitelist must mask volatile fields without masking
// real protocol content.
package hygiene_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type conformanceHTTP struct {
	Method  string            `json:"method"`
	Path    string            `json:"path"`
	Headers map[string]string `json:"headers"`
}

type conformanceAssertion struct {
	XPath string `json:"xpath"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

type conformanceExpect struct {
	HTTPStatus *int                   `json:"http_status"`
	SOAPAction string                 `json:"soap_action"`
	Assertions []conformanceAssertion `json:"assertions"`
	OK         *bool                  `json:"ok"`
	Error      string                 `json:"error"`
	Fields     map[string]string      `json:"fields"`
}

type conformancePreconditions struct {
	Auth string `json:"auth"`
}

type conformanceApplicability struct {
	Requires []string `json:"requires"`
}

type conformanceVector struct {
	ID            string                    `json:"id"`
	Kind          string                    `json:"kind"`
	Profile       string                    `json:"profile"`
	Service       string                    `json:"service"`
	Action        string                    `json:"action"`
	Preconditions *conformancePreconditions `json:"preconditions"`
	DeviceFixture string                    `json:"device_fixture"`
	HTTP          *conformanceHTTP          `json:"http"`
	Request       []string                  `json:"request"`
	Response      []string                  `json:"response"`
	Expect        conformanceExpect         `json:"expect"`
	Normalize     []string                  `json:"normalize"`
	Applicability *conformanceApplicability `json:"applicability"`
}

var (
	conformanceIDPattern = regexp.MustCompile(`^(server|client)/[a-z0-9-]+/[a-z0-9-]+/[a-z0-9-]+$`)
	// conformanceCapabilities is the v1.1 applicability vocabulary: a
	// harness declares which of these it implements; a vector that
	// requires one is skipped (with the reason logged) elsewhere.
	conformanceCapabilities = map[string]bool{
		"live-flow":             true,
		"multi-response-device": true,
	}
	conformanceServices = map[string]bool{
		"device": true, "media": true, "media2": true, "ptz": true, "events": true,
		"imaging": true, "analytics": true, "security": true, "discovery": true,
	}
	conformanceProfiles = map[string]bool{"S": true, "T": true, "M": true}
	conformanceAuth     = map[string]bool{"none": true, "required": true, "reject": true}
	conformanceOps      = map[string]bool{
		"present": true, "absent": true, "equals": true, "starts_with": true, "matches": true,
	}
)

// TestConformanceVectors validates every vector against schema v1 and
// pins the minimum coverage of the set.
func TestConformanceVectors(t *testing.T) {
	seen := map[string]string{}
	counts := map[string]int{}
	err := filepath.WalkDir("conformance/vectors", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".json") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		var v conformanceVector
		if err := dec.Decode(&v); err != nil {
			t.Fatalf("%s: schema v1 decode: %v", path, err)
		}
		validateConformanceVector(t, path, v)
		if prev, dup := seen[v.ID]; dup {
			t.Errorf("%s: duplicate id %q (already in %s)", path, v.ID, prev)
		}
		seen[v.ID] = path
		counts[v.Kind]++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if total := counts["server"] + counts["client"]; total < 30 {
		t.Errorf("vector set has %d entries, want >= 30 (P0)", total)
	}
	if counts["server"] < 10 || counts["client"] < 10 {
		t.Errorf("both kinds need >= 10 vectors, got server=%d client=%d", counts["server"], counts["client"])
	}
}

func validateConformanceVector(t *testing.T, path string, v conformanceVector) {
	t.Helper()
	if !conformanceIDPattern.MatchString(v.ID) {
		t.Errorf("%s: id %q must match <kind>/<service>/<action>/<case>", path, v.ID)
	}
	if parts := strings.Split(v.ID, "/"); len(parts) == 4 && parts[0] != v.Kind {
		t.Errorf("%s: kind %q disagrees with id %q", path, v.Kind, v.ID)
	}
	if v.Kind != "server" && v.Kind != "client" {
		t.Errorf("%s: kind must be server or client, got %q", path, v.Kind)
	}
	if v.Profile != "" && !conformanceProfiles[v.Profile] {
		t.Errorf("%s: unknown profile %q", path, v.Profile)
	}
	if !conformanceServices[v.Service] {
		t.Errorf("%s: unknown service %q", path, v.Service)
	}
	if v.Action == "" {
		t.Errorf("%s: action is required", path)
	}
	if v.Preconditions != nil && !conformanceAuth[v.Preconditions.Auth] {
		t.Errorf("%s: unknown precondition auth %q", path, v.Preconditions.Auth)
	}
	for _, rule := range v.Normalize {
		if _, ok := conformanceNormalizers[rule]; !ok {
			t.Errorf("%s: unknown normalization rule %q", path, rule)
		}
	}
	for _, a := range v.Expect.Assertions {
		if !conformanceOps[a.Op] {
			t.Errorf("%s: unknown assertion op %q", path, a.Op)
		}
		if a.XPath == "" {
			t.Errorf("%s: assertion without xpath", path)
		}
		if a.Op != "present" && a.Op != "absent" && a.Value == "" {
			t.Errorf("%s: assertion op %q needs a value", path, a.Op)
		}
	}
	switch v.Kind {
	case "server":
		if v.HTTP == nil || v.HTTP.Method != http.MethodPost || !strings.HasPrefix(v.HTTP.Path, "/onvif/") {
			t.Errorf("%s: server vectors need http {POST /onvif/...}", path)
		}
		if len(v.Request) == 0 {
			t.Errorf("%s: server vector without request lines", path)
		}
		if v.Expect.HTTPStatus == nil {
			t.Errorf("%s: server vector without expect.http_status", path)
		}
		if v.Expect.HTTPStatus != nil && *v.Expect.HTTPStatus == 200 && len(v.Expect.Assertions) == 0 {
			t.Errorf("%s: 200 responses need at least one assertion", path)
		}
	case "client":
		if len(v.Response) == 0 {
			t.Errorf("%s: client vector without response lines", path)
		}
		if v.Expect.OK == nil {
			t.Errorf("%s: client vector without expect.ok", path)
		}
		if v.Expect.OK != nil {
			if *v.Expect.OK && len(v.Expect.Fields) == 0 {
				t.Errorf("%s: ok client vector needs expect.fields", path)
			}
			if !*v.Expect.OK && v.Expect.Error == "" {
				t.Errorf("%s: failed client vector needs expect.error", path)
			}
		}
	}
	if v.Applicability != nil {
		if len(v.Applicability.Requires) == 0 {
			t.Errorf("%s: applicability without requires is a no-op", path)
		}
		seen := map[string]bool{}
		for _, capability := range v.Applicability.Requires {
			if !conformanceCapabilities[capability] {
				t.Errorf("%s: unknown applicability capability %q", path, capability)
			}
			if seen[capability] {
				t.Errorf("%s: duplicate applicability capability %q", path, capability)
			}
			seen[capability] = true
		}
	}
}

// TestConformanceMatrix validates the cross-matrix manifest (P2 plan).
func TestConformanceMatrix(t *testing.T) {
	data, err := os.ReadFile("conformance/matrix.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Version int    `json:"version"`
		Note    string `json:"note"`
		Pairs   []struct {
			Client  string   `json:"client"`
			Server  string   `json:"server"`
			Vectors []string `json:"vectors"`
		} `json:"pairs"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("matrix.json: %v", err)
	}
	if m.Version != 1 {
		t.Errorf("matrix version = %d, want 1", m.Version)
	}
	if len(m.Pairs) == 0 {
		t.Fatal("matrix has no pairs")
	}
	known := map[string]bool{"onvif-go": true, "onvif-rs": true, "onvif-c": true}
	for i, p := range m.Pairs {
		if !known[p.Client] || !known[p.Server] {
			t.Errorf("pair %d: unknown library %q/%q", i, p.Client, p.Server)
		}
		if p.Client == p.Server {
			t.Errorf("pair %d: client and server are both %q", i, p.Client)
		}
		if len(p.Vectors) == 0 {
			t.Errorf("pair %d: no vector selectors", i)
		}
	}
}

// conformanceNormalizers is the reference implementation of the v1
// normalization whitelist. Each rule masks exactly one volatile thing.
var conformanceNormalizers = map[string]func(string) string{
	"wsu-timestamp": func(s string) string { return maskElementText(s, `(?:wsu:)?(?:Created|Expires)`) },
	"message-id":    func(s string) string { return maskElementText(s, `(?:wsu:)?MessageID`) },
	"nonce":         func(s string) string { return maskElementText(s, `(?:wsse:)?Nonce`) },
	"utc-time": func(s string) string {
		re := regexp.MustCompile(`(?s)(<tt:UTCDateTime>).*?(</tt:UTCDateTime>)`)
		return maskElementText(re.ReplaceAllString(s, "${1}MASKED${2}"), `tt:UtcTime`)
	},
	"session-id": func(s string) string {
		return regexp.MustCompile(`(/sub/)[A-Za-z0-9._-]+`).ReplaceAllString(s, "${1}MASKED")
	},
}

func maskElementText(s, name string) string {
	re := regexp.MustCompile(`(<` + name + `(?:\s[^>]*)?>)[^<]*(</` + name + `>)`)
	return re.ReplaceAllString(s, "${1}MASKED${2}")
}

// TestConformanceNormalizationRules proves each rule masks its volatile
// field and nothing else: a document differing only in the masked field
// compares equal, while any other changed byte keeps it different.
func TestConformanceNormalizationRules(t *testing.T) {
	const stable = `<tt:Uri>rtsp://192.0.2.1/stream</tt:Uri>`
	cases := []struct {
		rule string
		a, b string // differ only in the volatile field
		c    string // differs from a in stable content
	}{
		{
			rule: "wsu-timestamp",
			a:    `<e><wsu:Created>2026-01-01T00:00:00Z</wsu:Created>` + stable + `</e>`,
			b:    `<e><wsu:Created>2027-02-02T11:11:11Z</wsu:Created>` + stable + `</e>`,
			c:    `<e><wsu:Created>2026-01-01T00:00:00Z</wsu:Created><tt:Uri>rtsp://192.0.2.1/other</tt:Uri></e>`,
		},
		{
			rule: "message-id",
			a:    `<e><wsu:MessageID>urn:uuid:11111111</wsu:MessageID>` + stable + `</e>`,
			b:    `<e><wsu:MessageID>urn:uuid:22222222</wsu:MessageID>` + stable + `</e>`,
			c:    `<e><wsu:MessageID>urn:uuid:11111111</wsu:MessageID><tt:Uri>rtsp://192.0.2.1/other</tt:Uri></e>`,
		},
		{
			rule: "nonce",
			a:    `<e><wsse:Nonce>QUFBQQ==</wsse:Nonce>` + stable + `</e>`,
			b:    `<e><wsse:Nonce>QkJCQg==</wsse:Nonce>` + stable + `</e>`,
			c:    `<e><wsse:Nonce>QUFBQQ==</wsse:Nonce><tt:Uri>rtsp://192.0.2.1/other</tt:Uri></e>`,
		},
		{
			rule: "utc-time",
			a:    `<e><tt:UTCDateTime><tt:Time><tt:Hour>1</tt:Hour></tt:Time></tt:UTCDateTime>` + stable + `</e>`,
			b:    `<e><tt:UTCDateTime><tt:Time><tt:Hour>2</tt:Hour></tt:Time></tt:UTCDateTime>` + stable + `</e>`,
			c:    `<e><tt:UTCDateTime><tt:Time><tt:Hour>1</tt:Hour></tt:Time></tt:UTCDateTime><tt:Uri>rtsp://192.0.2.1/other</tt:Uri></e>`,
		},
		{
			rule: "session-id",
			a:    `<e><wsnt:Address>http://192.0.2.5/sub/abc-123</wsnt:Address>` + stable + `</e>`,
			b:    `<e><wsnt:Address>http://192.0.2.5/sub/def-456</wsnt:Address>` + stable + `</e>`,
			c:    `<e><wsnt:Address>http://192.0.2.6/sub/abc-123</wsnt:Address>` + stable + `</e>`,
		},
	}
	for _, tc := range cases {
		normalize, ok := conformanceNormalizers[tc.rule]
		if !ok {
			t.Fatalf("no reference implementation for rule %q", tc.rule)
		}
		na, nb, nc := normalize(tc.a), normalize(tc.b), normalize(tc.c)
		if na != nb {
			t.Errorf("%s: rule must mask the volatile field\n a=%s\n b=%s", tc.rule, na, nb)
		}
		if na == nc {
			t.Errorf("%s: rule must not mask stable content: %s", tc.rule, na)
		}
	}
}

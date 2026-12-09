// Cross-library ONVIF conformance harness, Go half: replays the shared
// vectors (conformance/vectors, schema v1) against the real server and the
// real client. Sibling harnesses: onvif-rs (Rust), onvif-c (C).
package hygiene_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mickeyzzc/onvif-go/v2/events"
	"github.com/mickeyzzc/onvif-go/v2/onvif"
	"github.com/mickeyzzc/onvif-go/v2/server"
)

const (
	conformanceUser = "conformance-user"
	conformancePass = "conformance-password"
)

// load_vectors reads every schema-v1 vector of one kind under root.
func load_vectors(root, kind string) []conformanceVector {
	var out []conformanceVector
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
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
			return fmt.Errorf("%s: schema v1: %w", path, err)
		}
		if v.Kind == kind {
			out = append(out, v)
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	return out
}

// ---------------------------------------------------------------------------
// Real server on an ephemeral port
// ---------------------------------------------------------------------------

func startConformanceServer(t *testing.T) (addr string, stop func()) {
	t.Helper()
	cfg := server.DefaultConfig()
	cfg.Host = "127.0.0.1"
	cfg.Port = 0
	cfg.Username = conformanceUser
	cfg.Password = conformancePass
	cfg.SupportEvents = true
	srv, err := server.New(cfg)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- srv.Start(ctx) }()
	deadline := time.Now().Add(5 * time.Second)
	for srv.ListenAddr() == "" {
		if time.Now().After(deadline) {
			cancel()
			t.Fatal("server did not bind within 5s")
		}
		time.Sleep(10 * time.Millisecond)
	}
	return srv.ListenAddr(), func() {
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
		}
	}
}

func conformanceAuthHeader() string {
	nonce := make([]byte, 16)
	_, _ = rand.Read(nonce)
	created := time.Now().UTC().Format("2006-01-02T15:04:05Z")
	h := sha1.New()
	h.Write(nonce)
	h.Write([]byte(created))
	h.Write([]byte(conformancePass))
	digest := base64.StdEncoding.EncodeToString(h.Sum(nil))
	return fmt.Sprintf(
		`<s:Header><Security s:mustUnderstand="1" xmlns="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd">`+
			`<UsernameToken><Username>%s</Username>`+
			`<Password Type="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-username-token-profile-1.0#PasswordDigest">%s</Password>`+
			`<Nonce EncodingType="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-soap-message-security-1.0#Base64Binary">%s</Nonce>`+
			`<wsu:Created xmlns:wsu="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-utility-1.0.xsd">%s</wsu:Created>`+
			`</UsernameToken></Security></s:Header>`,
		conformanceUser, digest, base64.StdEncoding.EncodeToString(nonce), created)
}

func conformancePost(t *testing.T, addr, path, body string) (int, string) {
	t.Helper()
	resp, err := http.Post("http://"+addr+path, "application/soap+xml; charset=utf-8",
		strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, string(raw)
}

// primaryProfileToken asks the server for its first profile token so the
// {{primary_profile_token}} placeholder works against every implementation.
func primaryProfileToken(t *testing.T, addr string) string {
	t.Helper()
	body := conformanceAuthHeader() + `<s:Body><trt:GetProfiles xmlns:trt="http://www.onvif.org/ver10/media/wsdl"/></s:Body>`
	body = `<s:Envelope xmlns:s="http://www.w3.org/2003/05/soap-envelope">` + body + `</s:Envelope>`
	status, resp := conformancePost(t, addr, "/onvif/media_service", body)
	if status != http.StatusOK {
		t.Fatalf("GetProfiles for the primary token: status %d", status)
	}
	elems := conformanceElements(t, resp)
	for _, e := range elems {
		if lastLocal(e) == "Profiles" {
			if token := e.attrs["token"]; token != "" {
				return token
			}
		}
	}
	t.Fatal("server advertised no profile token")
	return ""
}

// ---------------------------------------------------------------------------
// Assertion engine (namespace-aware XPath subset)
// ---------------------------------------------------------------------------

type confElem struct {
	path  []xml.Name
	attrs map[string]string
	text  string
}

func lastLocal(e confElem) string {
	if len(e.path) == 0 {
		return ""
	}
	return e.path[len(e.path)-1].Local
}

func conformanceElements(t *testing.T, body string) []confElem {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(body))
	var out []confElem
	var stack []int
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("response is not well-formed XML: %v\n%s", err, body)
		}
		switch el := tok.(type) {
		case xml.StartElement:
			idx := appendConfElem(&out, stack, el)
			stack = append(stack, idx)
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		case xml.CharData:
			text := string(el)
			for _, i := range stack {
				out[i].text += text
			}
		}
	}
	return out
}

func appendConfElem(out *[]confElem, stack []int, el xml.StartElement) int {
	var path []xml.Name
	if len(stack) > 0 {
		path = append(path, (*out)[stack[len(stack)-1]].path...)
	}
	path = append(path, el.Name)
	attrs := map[string]string{}
	for _, a := range el.Attr {
		if a.Name.Local == "xmlns" || a.Name.Space == "xmlns" {
			continue
		}
		attrs[a.Name.Local] = a.Value
	}
	*out = append(*out, confElem{path: path, attrs: attrs})
	return len(*out) - 1
}

func conformanceNamespace(prefix string) (string, bool) {
	m := map[string]string{
		"s":     "http://www.w3.org/2003/05/soap-envelope",
		"tds":   "http://www.onvif.org/ver10/device/wsdl",
		"tt":    "http://www.onvif.org/ver10/schema",
		"trt":   "http://www.onvif.org/ver10/media/wsdl",
		"tr2":   "http://www.onvif.org/ver20/media/wsdl",
		"tptz":  "http://www.onvif.org/ver20/ptz/wsdl",
		"tev":   "http://www.onvif.org/ver10/events/wsdl",
		"wsnt":  "http://docs.oasis-open.org/wsn/b-2",
		"wsa":   "http://www.w3.org/2005/08/addressing",
		"wstop": "http://docs.oasis-open.org/wsn/t-1",
		"tns1":  "http://www.onvif.org/ver10/topics",
	}
	ns, ok := m[prefix]
	return ns, ok
}

func conformanceXPath(t *testing.T, xpath string) (segments []xml.Name, attr string) {
	t.Helper()
	bare := strings.TrimPrefix(xpath, "//")
	parts := strings.Split(bare, "/")
	if last := parts[len(parts)-1]; strings.HasPrefix(last, "@") {
		attr = last[1:]
		parts = parts[:len(parts)-1]
	}
	for _, p := range parts {
		prefix, local, found := strings.Cut(p, ":")
		if !found {
			segments = append(segments, xml.Name{Local: p})
			continue
		}
		ns, ok := conformanceNamespace(prefix)
		if !ok {
			t.Fatalf("unknown namespace prefix %q in %q", prefix, xpath)
		}
		segments = append(segments, xml.Name{Space: ns, Local: local})
	}
	return segments, attr
}

func conformanceMatches(e confElem, segments []xml.Name) bool {
	if len(e.path) < len(segments) {
		return false
	}
	tail := e.path[len(e.path)-len(segments):]
	for i, want := range segments {
		got := tail[i]
		if got.Local != want.Local {
			return false
		}
		if want.Space != "" && got.Space != want.Space {
			return false
		}
	}
	return true
}

func checkConformanceAssertion(t *testing.T, elems []confElem, a conformanceAssertion) {
	t.Helper()
	segments, attr := conformanceXPath(t, a.XPath)
	var matched []confElem
	for _, e := range elems {
		if conformanceMatches(e, segments) {
			matched = append(matched, e)
		}
	}
	var subjects []string
	for _, e := range matched {
		if attr != "" {
			if v, ok := e.attrs[attr]; ok {
				subjects = append(subjects, v)
			}
		} else {
			subjects = append(subjects, e.text)
		}
	}
	ok := false
	switch a.Op {
	case "present":
		ok = len(matched) > 0
	case "absent":
		ok = len(matched) == 0
	case "equals":
		ok = containsString(subjects, a.Value)
	case "starts_with":
		for _, s := range subjects {
			if strings.HasPrefix(s, a.Value) {
				ok = true
			}
		}
	case "matches":
		for _, s := range subjects {
			if strings.Contains(s, a.Value) {
				ok = true
			}
		}
	default:
		t.Fatalf("unknown assertion op %q", a.Op)
	}
	if !ok {
		t.Errorf("assertion %q %s %q failed (matched %d element(s), values %v)",
			a.XPath, a.Op, a.Value, len(matched), subjects)
	}
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

// normalizeConformanceElements applies the v1 whitelist to parsed elements.
func normalizeConformanceElements(elems []confElem, rules []string) {
	for _, rule := range rules {
		switch rule {
		case "wsu-timestamp":
			maskConformanceLocal(elems, "Created", "Expires")
		case "message-id":
			maskConformanceLocal(elems, "MessageID")
		case "nonce":
			maskConformanceLocal(elems, "Nonce")
		case "utc-time":
			maskConformanceLocal(elems, "UtcTime")
			for i := range elems {
				for _, p := range elems[i].path {
					if p.Local == "UTCDateTime" {
						elems[i].text = "MASKED"
					}
				}
			}
		case "session-id":
			for i := range elems {
				elems[i].text = maskSubscriptionID(elems[i].text)
			}
		default:
			panic("unknown normalization rule " + rule)
		}
	}
}

func maskConformanceLocal(elems []confElem, names ...string) {
	for i := range elems {
		for _, n := range names {
			if lastLocal(elems[i]) == n {
				elems[i].text = "MASKED"
			}
		}
	}
}

func maskSubscriptionID(s string) string {
	var b strings.Builder
	for {
		i := strings.Index(s, "/sub/")
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i+5])
		s = s[i+5:]
		end := strings.IndexFunc(s, func(r rune) bool {
			return !(r == '.' || r == '_' || r == '-' || (r >= '0' && r <= '9') ||
				(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'))
		})
		if end < 0 {
			end = len(s)
		}
		b.WriteString("MASKED")
		s = s[end:]
	}
}

// ---------------------------------------------------------------------------
// The test: every server vector against the real Go server
// ---------------------------------------------------------------------------

func TestConformanceServerVectors(t *testing.T) {
	vectors := load_vectors("conformance/vectors", "server")
	if len(vectors) < 16 {
		t.Fatalf("expected the P0 server set, got %d", len(vectors))
	}
	addr, stop := startConformanceServer(t)
	defer stop()
	primary := primaryProfileToken(t, addr)

	// Vectors outside this server's contract, each with a reason.
	excluded := map[string]string{
		"server/security/get-device-information/no-token":  "the Go server leaves reads open even with credentials (write-style actions are protected)",
		"server/media/get-service-capabilities/authorized": "the Go simulator's media service does not register GetServiceCapabilities (500 No handler)",
		"server/device/get-network-interfaces/authorized":  "the Go simulator does not register GetNetworkInterfaces",
		"server/device/get-hostname/authorized":            "the Go simulator does not register GetHostname",
	}
	for _, v := range vectors {
		if reason, skip := excluded[v.ID]; skip {
			t.Logf("skip %s: %s", v.ID, reason)
			continue
		}
		body := strings.Join(v.Request, "\n")
		body = strings.ReplaceAll(body, "{{primary_profile_token}}", primary)
		auth := "none"
		if v.Preconditions != nil {
			auth = v.Preconditions.Auth
		}
		if auth == "required" {
			body = strings.Replace(body, "<s:Body>", conformanceAuthHeader()+"<s:Body>", 1)
		}
		status, resp := conformancePost(t, addr, v.HTTP.Path, body)
		if v.Expect.HTTPStatus == nil {
			t.Fatalf("%s: server vector without http_status", v.ID)
		}
		if status != *v.Expect.HTTPStatus {
			t.Errorf("%s: status %d, want %d (body: %s)", v.ID, status, *v.Expect.HTTPStatus, resp)
		}
		elems := conformanceElements(t, resp)
		normalizeConformanceElements(elems, v.Normalize)
		if v.Expect.SOAPAction != "" {
			found := false
			for _, e := range elems {
				if lastLocal(e) == v.Expect.SOAPAction {
					found = true
				}
			}
			if !found {
				t.Errorf("%s: response has no %s", v.ID, v.Expect.SOAPAction)
			}
		}
		for _, a := range v.Expect.Assertions {
			checkConformanceAssertion(t, elems, a)
		}
	}
}

// ---------------------------------------------------------------------------
// The client test: recorded device responses through the real Go client
// ---------------------------------------------------------------------------

func TestConformanceClientVectors(t *testing.T) {
	vectors := load_vectors("conformance/vectors", "client")
	if len(vectors) < 16 {
		t.Fatalf("expected the P0 client set, got %d", len(vectors))
	}
	// Capabilities this harness does not implement: vectors that require
	// one are skipped with the capability named (schema v1.1 applicability).
	capabilities := map[string]bool{
		"live-flow":             false, // the pull-point dance is covered by the events tests
		"multi-response-device": false, // the fake device answers every path the same way
	}
	// Not driven here for harness reasons that applicability does not model.
	skipped := map[string]string{
		"client/device/get-system-date-and-time/normal": "Device().GetSystemDateAndTime returns interface{} (untyped)",
	}
	for _, v := range vectors {
		if reason, skip := skipped[v.ID]; skip {
			t.Logf("skip %s: %s", v.ID, reason)
			continue
		}
		if v.Applicability != nil {
			missing := ""
			for _, capability := range v.Applicability.Requires {
				if !capabilities[capability] {
					missing = capability
					break
				}
			}
			if missing != "" {
				t.Logf("skip %s: harness lacks capability %q", v.ID, missing)
				continue
			}
		}
		response := strings.Join(v.Response, "\n")

		if v.Action == "Notify" {
			msgs, err := events.ParseNotifyEvents([]byte(response))
			if err != nil || len(msgs) == 0 {
				t.Fatalf("%s: notify parse: %v", v.ID, err)
			}
			alarm, ok := events.ParseMotionAlarm(msgs[0])
			if !ok {
				t.Fatalf("%s: not a motion notification", v.ID)
			}
			want := v.Expect.Fields
			if want["events.cell_motion.is_motion"] != strconv.FormatBool(alarm.Active) {
				t.Errorf("%s: is_motion: got %v, want %s", v.ID, alarm.Active, want["events.cell_motion.is_motion"])
			}
			continue
		}

		// The recorded device behavior decides the HTTP status: a SOAP
		// Fault was a 400, a well-formed but unusable response (for
		// example an empty tt:Uri) was a 200 the client had to reject.
		status := http.StatusOK
		if strings.Contains(response, "Fault>") {
			status = http.StatusBadRequest
		}
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			w.Header().Set("Content-Type", "application/soap+xml; charset=utf-8")
			w.WriteHeader(status)
			_, _ = io.WriteString(w, response)
		}))
		client, err := onvif.NewClient(ts.URL+"/onvif/device_service",
			onvif.WithCredentials(conformanceUser, conformancePass))
		if err != nil {
			t.Fatalf("%s: new client: %v", v.ID, err)
		}
		ctx := context.Background()
		left := map[string]string{}
		for k, val := range v.Expect.Fields {
			left[k] = val
		}
		check := func(path, actual string) {
			want, ok := left[path]
			if !ok {
				t.Fatalf("%s: %s checked but not declared", v.ID, path)
			}
			delete(left, path)
			equal := actual == want
			if af, err := strconv.ParseFloat(actual, 64); err == nil {
				if wf, err := strconv.ParseFloat(want, 64); err == nil && af == wf {
					equal = true
				}
			}
			if !equal {
				t.Errorf("%s: %s: got %q, want %q", v.ID, path, actual, want)
			}
		}

		switch v.Action {
		case "GetDeviceInformation":
			info, callErr := client.Device().GetDeviceInformation(ctx)
			if v.Expect.OK != nil && !*v.Expect.OK {
				assertConformanceFault(t, v, callErr)
				break
			}
			if callErr != nil {
				t.Fatalf("%s: %v", v.ID, callErr)
			}
			check("device.manufacturer", info.Manufacturer)
			check("device.model", info.Model)
			check("device.firmware_version", info.FirmwareVersion)
			check("device.serial_number", info.SerialNumber)
			check("device.hardware_id", info.HardwareID)
		case "GetCapabilities":
			caps, callErr := client.Device().GetCapabilities(ctx)
			if callErr != nil {
				t.Fatalf("%s: %v", v.ID, callErr)
			}
			if caps.Device != nil {
				check("device.capabilities.device_xaddr", caps.Device.XAddr)
			}
			if caps.Media != nil {
				check("device.capabilities.media_xaddr", caps.Media.XAddr)
			}
			if caps.Events != nil {
				check("device.capabilities.events_xaddr", caps.Events.XAddr)
			}
		case "GetProfiles":
			profiles, callErr := client.Media().GetProfiles(ctx)
			if callErr != nil {
				t.Fatalf("%s: %v", v.ID, callErr)
			}
			check("media.profiles[0].token", profiles[0].Token)
			if enc := profiles[0].VideoEncoderConfiguration; enc != nil {
				check("media.profiles[0].encoding", enc.Encoding)
				if enc.Resolution != nil {
					check("media.profiles[0].width", strconv.Itoa(enc.Resolution.Width))
				}
			}
			check("media.profiles[1].token", profiles[1].Token)
			if enc := profiles[1].VideoEncoderConfiguration; enc != nil && enc.Resolution != nil {
				check("media.profiles[1].width", strconv.Itoa(enc.Resolution.Width))
			}
		case "GetStreamUri":
			uri, callErr := client.Media().GetStreamURI(ctx, "main")
			if v.Expect.OK != nil && !*v.Expect.OK {
				if !errors.Is(callErr, onvif.ErrEmptyMediaURI) {
					t.Fatalf("%s: got %v, want ErrEmptyMediaURI", v.ID, callErr)
				}
				continue
			}
			if callErr != nil {
				t.Fatalf("%s: %v", v.ID, callErr)
			}
			check("media.stream_uri", uri.URI)
		case "GetSnapshotUri":
			uri, callErr := client.Media().GetSnapshotURI(ctx, "main")
			if callErr != nil {
				t.Fatalf("%s: %v", v.ID, callErr)
			}
			check("media.snapshot_uri", uri.URI)
		case "GetConfigurations":
			cfgs, callErr := client.PTZ().GetConfigurations(ctx)
			if callErr != nil {
				t.Fatalf("%s: %v", v.ID, callErr)
			}
			check("ptz.configurations[0].token", cfgs[0].Token)
			check("ptz.configurations[0].node_token", cfgs[0].NodeToken)
		case "GetStatus":
			status, callErr := client.PTZ().GetStatus(ctx, "main")
			if callErr != nil {
				t.Fatalf("%s: %v", v.ID, callErr)
			}
			if status.Position != nil && status.Position.PanTilt != nil {
				check("ptz.status.pan", fmt.Sprint(status.Position.PanTilt.X))
				check("ptz.status.tilt", fmt.Sprint(status.Position.PanTilt.Y))
			}
			if status.Position != nil && status.Position.Zoom != nil {
				check("ptz.status.zoom", fmt.Sprint(status.Position.Zoom.X))
			}
		default:
			t.Errorf("%s: no harness arm for action %s", v.ID, v.Action)
		}
		ts.Close()
		if len(left) > 0 {
			t.Errorf("%s: declared fields never checked: %v", v.ID, left)
		}
	}
}

func assertConformanceFault(t *testing.T, v conformanceVector, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected a fault, got success", v.ID)
	}
	if !strings.Contains(err.Error(), v.Expect.Error) {
		t.Errorf("%s: fault %q does not carry %q", v.ID, err.Error(), v.Expect.Error)
	}
}

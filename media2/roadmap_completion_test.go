package media2_test

import (
	"context"
	"encoding/xml"
	"errors"
	"strings"
	"testing"

	"github.com/mickeyzzc/onvif-go/v2/internal/testutil"
	"github.com/mickeyzzc/onvif-go/v2/media2"
)

func TestCreateProfileWireAndResponse(t *testing.T) {
	var reqXML string
	caller := testutil.NewFakeCaller("http://fake/media2", func(action, body string) (string, error) {
		if action != "tr2:CreateProfile" {
			return "", errors.New("unexpected action " + action)
		}
		reqXML = body

		return `<CreateProfileResponse><Token>prof-new</Token></CreateProfileResponse>`, nil
	})

	profile, err := media2.New(caller).CreateProfile(context.Background(), "Front door", []media2.ConfigurationRef{
		{Type: "VideoSource", Token: "vsc-1"},
		{Type: "VideoEncoder"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if profile.Token != "prof-new" || profile.Name != "Front door" || profile.Fixed {
		t.Errorf("profile = %+v", profile)
	}

	var env struct {
		XMLName xml.Name `xml:"http://www.onvif.org/ver20/media/wsdl CreateProfile"`
		Name    string   `xml:"http://www.onvif.org/ver20/media/wsdl Name"`
		Config  []struct {
			Type  string `xml:"http://www.onvif.org/ver20/media/wsdl Type"`
			Token string `xml:"http://www.onvif.org/ver20/media/wsdl Token"`
		} `xml:"http://www.onvif.org/ver20/media/wsdl Configuration"`
	}
	if err := xml.Unmarshal([]byte(reqXML), &env); err != nil {
		t.Fatalf("decode request: %v\n%s", err, reqXML)
	}

	if env.Name != "Front door" || len(env.Config) != 2 {
		t.Fatalf("request = %+v\nraw: %s", env, reqXML)
	}
	if env.Config[0].Type != "VideoSource" || env.Config[0].Token != "vsc-1" {
		t.Errorf("first configuration = %+v", env.Config[0])
	}
	if env.Config[1].Type != "VideoEncoder" || env.Config[1].Token != "" {
		t.Errorf("second configuration = %+v", env.Config[1])
	}
	if !strings.Contains(reqXML, `xmlns:tr2="http://www.onvif.org/ver20/media/wsdl"`) {
		t.Errorf("request missing tr2 namespace declaration:\n%s", reqXML)
	}
}

func TestDeleteProfileWire(t *testing.T) {
	var reqXML string
	caller := testutil.NewFakeCaller("http://fake/media2", func(action, body string) (string, error) {
		if action != "tr2:DeleteProfile" {
			return "", errors.New("unexpected action " + action)
		}
		reqXML = body

		return `<DeleteProfileResponse/>`, nil
	})

	if err := media2.New(caller).DeleteProfile(context.Background(), "prof-1"); err != nil {
		t.Fatal(err)
	}

	var env struct {
		XMLName xml.Name `xml:"http://www.onvif.org/ver20/media/wsdl DeleteProfile"`
		Token   string   `xml:"http://www.onvif.org/ver20/media/wsdl Token"`
	}
	if err := xml.Unmarshal([]byte(reqXML), &env); err != nil {
		t.Fatalf("decode request: %v\n%s", err, reqXML)
	}
	if env.Token != "prof-1" {
		t.Errorf("token = %q (raw: %s)", env.Token, reqXML)
	}
}

const osdResponse = `<GetOSDsResponse>
	<OSDs token="osd-1">
		<VideoSourceConfigurationToken>vsc-1</VideoSourceConfigurationToken>
		<Type>Text</Type>
		<Position><Type>Custom</Type><Pos x="0.25" y="0.75"/></Position>
		<TextString IsPersistentText="true">
			<Type>Plain</Type>
			<DateFormat>yyyy-MM-dd</DateFormat>
			<TimeFormat>HH:mm:ss</TimeFormat>
			<FontSize>24</FontSize>
			<FontColor Transparent="20"><Color X="1" Y="0.5" Z="0" Colorspace="http://www.onvif.org/ver10/colorspace/RGB" Likelihood="0.9"/></FontColor>
			<BackgroundColor Transparent="80"><Color X="0" Y="0" Z="0"/></BackgroundColor>
			<PlainText>Front door</PlainText>
		</TextString>
	</OSDs>
	<OSDs token="osd-2">
		<VideoSourceConfigurationToken>vsc-1</VideoSourceConfigurationToken>
		<Type>Image</Type>
		<Position><Type>UpperLeft</Type></Position>
		<Image><ImgPath>http://example/logo.png</ImgPath></Image>
	</OSDs>
</GetOSDsResponse>`

func TestGetOSDsParsesConfigurationAndNamespace(t *testing.T) {
	var reqXML string
	caller := testutil.NewFakeCaller("http://fake/media2", func(action, body string) (string, error) {
		if action != "tr2:GetOSDs" {
			return "", errors.New("unexpected action " + action)
		}
		reqXML = body

		return osdResponse, nil
	})

	osds, err := media2.New(caller).GetOSDs(context.Background(), "vsc-1")
	if err != nil {
		t.Fatal(err)
	}

	var req struct {
		XMLName xml.Name `xml:"http://www.onvif.org/ver20/media/wsdl GetOSDs"`
		Config  string   `xml:"http://www.onvif.org/ver20/media/wsdl ConfigurationToken"`
	}
	if err := xml.Unmarshal([]byte(reqXML), &req); err != nil {
		t.Fatalf("decode request: %v\n%s", err, reqXML)
	}
	if req.Config != "vsc-1" {
		t.Errorf("configuration token = %q\n%s", req.Config, reqXML)
	}

	if len(osds) != 2 {
		t.Fatalf("osds = %d, want 2", len(osds))
	}

	osd := osds[0]
	if osd.Token != "osd-1" || osd.VideoSourceConfigurationToken != "vsc-1" || osd.Type != "Text" {
		t.Errorf("osd identity = %+v", osd)
	}
	if osd.Position == nil || osd.Position.Type != "Custom" || osd.Position.Pos == nil ||
		osd.Position.Pos.X != 0.25 || osd.Position.Pos.Y != 0.75 {
		t.Errorf("position = %+v", osd.Position)
	}
	text := osd.TextString
	if text == nil || text.Type != "Plain" || text.DateFormat != "yyyy-MM-dd" ||
		text.TimeFormat != "HH:mm:ss" || text.FontSize != 24 || text.PlainText != "Front door" {
		t.Errorf("text string = %+v", text)
	}
	if text.IsPersistentText == nil || !*text.IsPersistentText {
		t.Errorf("IsPersistentText = %v, want true", text.IsPersistentText)
	}
	if text.FontColor == nil || text.FontColor.Transparent == nil || *text.FontColor.Transparent != 20 ||
		text.FontColor.Color == nil || text.FontColor.Color.X != 1 || text.FontColor.Color.Y != 0.5 ||
		text.FontColor.Color.Colorspace != "http://www.onvif.org/ver10/colorspace/RGB" ||
		text.FontColor.Color.Likelihood == nil || *text.FontColor.Color.Likelihood != 0.9 {
		t.Errorf("font color = %+v", text.FontColor)
	}
	if text.BackgroundColor == nil || text.BackgroundColor.Transparent == nil || *text.BackgroundColor.Transparent != 80 {
		t.Errorf("background color = %+v", text.BackgroundColor)
	}

	second := osds[1]
	if second.Type != "Image" || second.Image == nil || second.Image.ImgPath != "http://example/logo.png" {
		t.Errorf("image osd = %+v", second)
	}
}

func TestGetOSDUsesOSDTokenFilter(t *testing.T) {
	var reqXML string
	caller := testutil.NewFakeCaller("http://fake/media2", func(action, body string) (string, error) {
		if action != "tr2:GetOSDs" {
			return "", errors.New("unexpected action " + action)
		}
		reqXML = body

		return osdResponse, nil
	})

	osd, err := media2.New(caller).GetOSD(context.Background(), "osd-1")
	if err != nil {
		t.Fatal(err)
	}
	if osd == nil || osd.Token != "osd-1" {
		t.Fatalf("osd = %+v", osd)
	}

	var req struct {
		XMLName xml.Name `xml:"http://www.onvif.org/ver20/media/wsdl GetOSDs"`
		Token   string   `xml:"http://www.onvif.org/ver20/media/wsdl OSDToken"`
	}
	if err := xml.Unmarshal([]byte(reqXML), &req); err != nil {
		t.Fatalf("decode request: %v\n%s", err, reqXML)
	}
	if req.Token != "osd-1" {
		t.Errorf("OSDToken = %q\n%s", req.Token, reqXML)
	}

	empty := testutil.NewFakeCaller("http://fake/media2", func(string, string) (string, error) {
		return `<GetOSDsResponse/>`, nil
	})
	if osd, err := media2.New(empty).GetOSD(context.Background(), "missing"); !errors.Is(err, media2.ErrOSDNotFound) || osd != nil {
		t.Errorf("missing OSD = %+v, %v; want nil, ErrOSDNotFound", osd, err)
	}
}

func TestSetOSDWritesSchemaNamespaces(t *testing.T) {
	var reqXML string
	caller := testutil.NewFakeCaller("http://fake/media2", func(action, body string) (string, error) {
		if action != "tr2:SetOSD" {
			return "", errors.New("unexpected action " + action)
		}
		reqXML = body

		return `<SetOSDResponse/>`, nil
	})

	persistent := true
	transparent := 25
	err := media2.New(caller).SetOSD(context.Background(), &media2.OSDConfiguration{
		Token:                         "osd-1",
		VideoSourceConfigurationToken: "vsc-1",
		Type:                          "Text",
		Position: &media2.OSDPosition{
			Type: "Custom",
			Pos:  &media2.Point{X: 0.1, Y: 0.2},
		},
		TextString: &media2.OSDTextConfiguration{
			Type:             "Plain",
			FontSize:         18,
			IsPersistentText: &persistent,
			FontColor: &media2.OSDColor{
				Transparent: &transparent,
				Color:       &media2.Color{X: 1, Y: 0.5, Z: 0, Colorspace: "RGB"},
			},
			PlainText: "Gate",
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	var env struct {
		XMLName xml.Name `xml:"http://www.onvif.org/ver20/media/wsdl SetOSD"`
		OSD     struct {
			Token                         string `xml:"token,attr"`
			VideoSourceConfigurationToken string `xml:"http://www.onvif.org/ver10/schema VideoSourceConfigurationToken"`
			Type                          string `xml:"http://www.onvif.org/ver10/schema Type"`
			Position                      struct {
				Type string `xml:"http://www.onvif.org/ver10/schema Type"`
				Pos  struct {
					X float32 `xml:"x,attr"`
					Y float32 `xml:"y,attr"`
				} `xml:"http://www.onvif.org/ver10/schema Pos"`
			} `xml:"http://www.onvif.org/ver10/schema Position"`
			TextString struct {
				Type             string `xml:"http://www.onvif.org/ver10/schema Type"`
				FontSize         int    `xml:"http://www.onvif.org/ver10/schema FontSize"`
				IsPersistentText bool   `xml:"IsPersistentText,attr"`
				FontColor        struct {
					Transparent int `xml:"Transparent,attr"`
					Color       struct {
						X float32 `xml:"X,attr"`
					} `xml:"http://www.onvif.org/ver10/schema Color"`
				} `xml:"http://www.onvif.org/ver10/schema FontColor"`
				PlainText string `xml:"http://www.onvif.org/ver10/schema PlainText"`
			} `xml:"http://www.onvif.org/ver10/schema TextString"`
		} `xml:"http://www.onvif.org/ver20/media/wsdl OSD"`
	}
	if err := xml.Unmarshal([]byte(reqXML), &env); err != nil {
		t.Fatalf("decode request (namespaces): %v\n%s", err, reqXML)
	}

	osd := env.OSD
	if osd.Token != "osd-1" || osd.VideoSourceConfigurationToken != "vsc-1" || osd.Type != "Text" {
		t.Errorf("OSD header not in expected namespaces: %+v\n%s", osd, reqXML)
	}
	if osd.Position.Type != "Custom" || osd.Position.Pos.X != 0.1 || osd.Position.Pos.Y != 0.2 {
		t.Errorf("position not in tt namespace: %+v\n%s", osd.Position, reqXML)
	}
	if osd.TextString.Type != "Plain" || osd.TextString.FontSize != 18 ||
		!osd.TextString.IsPersistentText || osd.TextString.PlainText != "Gate" ||
		osd.TextString.FontColor.Transparent != 25 || osd.TextString.FontColor.Color.X != 1 {
		t.Errorf("text string not in tt namespace: %+v\n%s", osd.TextString, reqXML)
	}
	if !strings.Contains(reqXML, `xmlns:tt="http://www.onvif.org/ver10/schema"`) {
		t.Errorf("missing xmlns:tt declaration:\n%s", reqXML)
	}
}

func TestCreateAndDeleteOSDWire(t *testing.T) {
	var actions []string
	var bodies []string
	caller := testutil.NewFakeCaller("http://fake/media2", func(action, body string) (string, error) {
		actions = append(actions, action)
		bodies = append(bodies, body)
		if action == "tr2:CreateOSD" {
			return `<CreateOSDResponse><OSDToken>osd-new</OSDToken></CreateOSDResponse>`, nil
		}
		if action == "tr2:DeleteOSD" {
			return `<DeleteOSDResponse/>`, nil
		}

		return "", errors.New("unexpected action " + action)
	})

	created, err := media2.New(caller).CreateOSD(context.Background(), &media2.OSDConfiguration{
		VideoSourceConfigurationToken: "vsc-1",
		Type:                          "Text",
		TextString:                    &media2.OSDTextConfiguration{Type: "Plain", PlainText: "Hi"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.Token != "osd-new" {
		t.Errorf("created token = %q", created.Token)
	}

	if err := media2.New(caller).DeleteOSD(context.Background(), "osd-new"); err != nil {
		t.Fatal(err)
	}

	if len(actions) != 2 || actions[0] != "tr2:CreateOSD" || actions[1] != "tr2:DeleteOSD" {
		t.Fatalf("actions = %v", actions)
	}

	var create struct {
		XMLName xml.Name `xml:"http://www.onvif.org/ver20/media/wsdl CreateOSD"`
		OSD     struct {
			VideoSourceConfigurationToken string `xml:"http://www.onvif.org/ver10/schema VideoSourceConfigurationToken"`
			Type                          string `xml:"http://www.onvif.org/ver10/schema Type"`
			TextString                    struct {
				PlainText string `xml:"http://www.onvif.org/ver10/schema PlainText"`
			} `xml:"http://www.onvif.org/ver10/schema TextString"`
		} `xml:"http://www.onvif.org/ver20/media/wsdl OSD"`
	}
	if err := xml.Unmarshal([]byte(bodies[0]), &create); err != nil {
		t.Fatalf("decode CreateOSD: %v\n%s", err, bodies[0])
	}
	if create.OSD.VideoSourceConfigurationToken != "vsc-1" || create.OSD.Type != "Text" ||
		create.OSD.TextString.PlainText != "Hi" {
		t.Errorf("CreateOSD payload not in expected namespaces:\n%s", bodies[0])
	}

	var del struct {
		XMLName xml.Name `xml:"http://www.onvif.org/ver20/media/wsdl DeleteOSD"`
		Token   string   `xml:"http://www.onvif.org/ver20/media/wsdl OSDToken"`
	}
	if err := xml.Unmarshal([]byte(bodies[1]), &del); err != nil {
		t.Fatalf("decode DeleteOSD: %v\n%s", err, bodies[1])
	}
	if del.Token != "osd-new" {
		t.Errorf("DeleteOSD token = %q\n%s", del.Token, bodies[1])
	}
}

func TestGetOSDOptionsParsesSchema(t *testing.T) {
	var reqXML string
	caller := testutil.NewFakeCaller("http://fake/media2", func(action, body string) (string, error) {
		if action != "tr2:GetOSDOptions" {
			return "", errors.New("unexpected action " + action)
		}
		reqXML = body

		return `<GetOSDOptionsResponse>
			<OSDOptions>
				<MaximumNumberOfOSDs Total="8" Image="2" PlainText="3" Date="1" Time="1" DateAndTime="1"/>
				<Type>Text</Type>
				<Type>Image</Type>
				<PositionOption>UpperLeft</PositionOption>
				<PositionOption>Custom</PositionOption>
				<TextOption>
					<Type>Plain</Type>
					<Type>Date</Type>
					<FontSizeRange><Min>8</Min><Max>48</Max></FontSizeRange>
					<DateFormat>yyyy-MM-dd</DateFormat>
					<TimeFormat>HH:mm:ss</TimeFormat>
					<FontColor>
						<Color><ColorList X="1" Y="0" Z="0" Colorspace="RGB"/></Color>
						<Transparent><Min>0</Min><Max>100</Max></Transparent>
					</FontColor>
				</TextOption>
				<ImageOption FormatsSupported="image/png image/jpeg" MaxSize="65536" MaxWidth="320" MaxHeight="240">
					<ImagePath>http://example/logo.png</ImagePath>
				</ImageOption>
			</OSDOptions>
		</GetOSDOptionsResponse>`, nil
	})

	opts, err := media2.New(caller).GetOSDOptions(context.Background(), "vsc-1")
	if err != nil {
		t.Fatal(err)
	}

	var req struct {
		XMLName xml.Name `xml:"http://www.onvif.org/ver20/media/wsdl GetOSDOptions"`
		Config  string   `xml:"http://www.onvif.org/ver20/media/wsdl ConfigurationToken"`
	}
	if err := xml.Unmarshal([]byte(reqXML), &req); err != nil {
		t.Fatalf("decode request: %v\n%s", err, reqXML)
	}
	if req.Config != "vsc-1" {
		t.Errorf("configuration token = %q", req.Config)
	}

	if opts.MaximumNumberOfOSDs.Total != 8 || opts.MaximumNumberOfOSDs.Image != 2 ||
		opts.MaximumNumberOfOSDs.PlainText != 3 || opts.MaximumNumberOfOSDs.DateAndTime != 1 {
		t.Errorf("maximum OSDs = %+v", opts.MaximumNumberOfOSDs)
	}
	if len(opts.Types) != 2 || opts.Types[1] != "Image" ||
		len(opts.PositionOptions) != 2 || opts.PositionOptions[1] != "Custom" {
		t.Errorf("types/positions = %v / %v", opts.Types, opts.PositionOptions)
	}
	text := opts.TextOption
	if text == nil || len(text.Types) != 2 || text.Types[1] != "Date" {
		t.Fatalf("text option = %+v", text)
	}
	if text.FontSizeRange == nil || text.FontSizeRange.Min != 8 || text.FontSizeRange.Max != 48 {
		t.Errorf("font size range = %+v", text.FontSizeRange)
	}
	if len(text.DateFormats) != 1 || len(text.TimeFormats) != 1 {
		t.Errorf("date/time formats = %v / %v", text.DateFormats, text.TimeFormats)
	}
	if text.FontColor == nil || text.FontColor.Color == nil || len(text.FontColor.Color.Colors) != 1 ||
		text.FontColor.Color.Colors[0].X != 1 || text.FontColor.Color.Colors[0].Colorspace != "RGB" ||
		text.FontColor.Transparent == nil || text.FontColor.Transparent.Max != 100 {
		t.Errorf("font color options = %+v", text.FontColor)
	}
	img := opts.ImageOption
	if img == nil || len(img.ImagePaths) != 1 || img.ImagePaths[0] != "http://example/logo.png" ||
		len(img.FormatsSupported) != 2 || img.FormatsSupported[1] != "image/jpeg" ||
		img.MaxSize != 65536 || img.MaxWidth != 320 || img.MaxHeight != 240 {
		t.Errorf("image option = %+v", img)
	}
}

func TestMedia2NewOpsCallerFailure(t *testing.T) {
	caller := testutil.NewFakeCaller("http://fake/media2", func(string, string) (string, error) {
		return "", errors.New("device unreachable")
	})

	svc := media2.New(caller)
	if _, err := svc.CreateProfile(context.Background(), "x", nil); err == nil {
		t.Error("CreateProfile error not propagated")
	}
	if err := svc.DeleteProfile(context.Background(), "p"); err == nil {
		t.Error("DeleteProfile error not propagated")
	}
	if _, err := svc.GetOSDs(context.Background(), ""); err == nil {
		t.Error("GetOSDs error not propagated")
	}
	if _, err := svc.GetOSDOptions(context.Background(), "vsc"); err == nil {
		t.Error("GetOSDOptions error not propagated")
	}
	if err := svc.SetOSD(context.Background(), &media2.OSDConfiguration{}); err == nil {
		t.Error("SetOSD error not propagated")
	}
	if _, err := svc.CreateOSD(context.Background(), &media2.OSDConfiguration{}); err == nil {
		t.Error("CreateOSD error not propagated")
	}
	if err := svc.DeleteOSD(context.Background(), "osd"); err == nil {
		t.Error("DeleteOSD error not propagated")
	}
	if err := svc.SetOSD(context.Background(), nil); err == nil {
		t.Error("SetOSD nil guard missing")
	}
	if _, err := svc.CreateOSD(context.Background(), nil); err == nil {
		t.Error("CreateOSD nil guard missing")
	}
}

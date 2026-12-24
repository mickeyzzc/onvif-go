package ptz

import (
	"context"
	"encoding/xml"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mickeyzzc/onvif-go/v2/internal/testutil"
	"github.com/mickeyzzc/onvif-go/v2/types"
)

// Issue #190: PresetTour service support.

const presetToursResponse = `<GetPresetToursResponse>
	<PresetTour token="tour-1">
		<Name>Perimeter</Name>
		<Status>
			<State>Touring</State>
			<CurrentTourSpot>
				<PresetDetail><PresetToken>preset-2</PresetToken></PresetDetail>
			</CurrentTourSpot>
		</Status>
		<AutoStart>true</AutoStart>
		<StartingCondition RandomPresetOrder="true">
			<RecurringTime>3</RecurringTime>
			<RecurringDuration>PT30S</RecurringDuration>
			<Direction>Backward</Direction>
		</StartingCondition>
		<TourSpot>
			<PresetDetail><PresetToken>preset-1</PresetToken></PresetDetail>
			<Speed><PanTilt x="0.5" y="-0.25"/><Zoom x="0.125"/></Speed>
			<StayTime>PT5S</StayTime>
		</TourSpot>
		<TourSpot>
			<PresetDetail>
				<PTZPosition><PanTilt x="10" y="20"/><Zoom x="1.5"/></PTZPosition>
			</PresetDetail>
		</TourSpot>
		<TourSpot>
			<PresetDetail><Home>true</Home></PresetDetail>
		</TourSpot>
	</PresetTour>
</GetPresetToursResponse>`

const presetTourOptionsResponse = `<GetPresetTourOptionsResponse>
	<Options>
		<AutoStart>true</AutoStart>
		<StartingCondition>
			<RecurringTime><Min>1</Min><Max>5</Max></RecurringTime>
			<RecurringDuration><Min>PT10S</Min><Max>PT1M</Max></RecurringDuration>
			<Direction>Forward</Direction>
			<Direction>Backward</Direction>
		</StartingCondition>
		<TourSpot>
			<PresetDetail>
				<PresetToken>preset-1</PresetToken>
				<PresetToken>preset-2</PresetToken>
				<Home>true</Home>
				<PanTiltPositionSpace>
					<URI>http://www.onvif.org/ver10/tptz/PanTiltSpaces/PositionGenericSpace</URI>
					<XRange><Min>-1</Min><Max>1</Max></XRange>
					<YRange><Min>-2</Min><Max>2</Max></YRange>
				</PanTiltPositionSpace>
				<ZoomPositionSpace>
					<URI>http://www.onvif.org/ver10/tptz/ZoomSpaces/PositionGenericSpace</URI>
					<XRange><Min>0</Min><Max>1</Max></XRange>
				</ZoomPositionSpace>
			</PresetDetail>
			<StayTime><Min>PT1S</Min><Max>PT10S</Max></StayTime>
		</TourSpot>
	</Options>
</GetPresetTourOptionsResponse>`

func TestGetPresetToursParses(t *testing.T) {
	svc := New(testutil.NewFakeCaller("http://fake/ptz", func(action, reqXML string) (string, error) {
		if action != "tptz:GetPresetTours" {
			return "", errors.New("unexpected action " + action)
		}

		if !strings.Contains(reqXML, "<tptz:ProfileToken>profile-1</tptz:ProfileToken>") {
			t.Errorf("request missing profile token:\n%s", reqXML)
		}

		return presetToursResponse, nil
	}))

	tours, err := svc.GetPresetTours(context.Background(), "profile-1")
	if err != nil {
		t.Fatalf("GetPresetTours: %v", err)
	}

	if len(tours) != 1 {
		t.Fatalf("tours = %d, want 1", len(tours))
	}

	tour := tours[0]
	if tour.Token != "tour-1" || tour.Name != "Perimeter" || !tour.AutoStart {
		t.Errorf("tour header = %+v", tour)
	}

	if tour.Status.State != PresetTourStateTouring {
		t.Errorf("State = %q, want %q", tour.Status.State, PresetTourStateTouring)
	}

	if tour.Status.CurrentTourSpot == nil || tour.Status.CurrentTourSpot.PresetDetail.PresetToken != "preset-2" {
		t.Errorf("CurrentTourSpot = %+v", tour.Status.CurrentTourSpot)
	}

	cond := tour.StartingCondition
	if cond.RecurringTime == nil || *cond.RecurringTime != 3 {
		t.Errorf("RecurringTime = %v, want 3", cond.RecurringTime)
	}

	if cond.RecurringDuration != 30*time.Second {
		t.Errorf("RecurringDuration = %v, want 30s", cond.RecurringDuration)
	}

	if cond.Direction != PresetTourDirectionBackward {
		t.Errorf("Direction = %q, want Backward", cond.Direction)
	}

	if !cond.RandomPresetOrder {
		t.Error("RandomPresetOrder = false, want true")
	}

	if len(tour.TourSpots) != 3 {
		t.Fatalf("TourSpots = %d, want 3", len(tour.TourSpots))
	}

	spot := tour.TourSpots[0]
	if spot.PresetDetail.PresetToken != "preset-1" {
		t.Errorf("spot 0 preset token = %q", spot.PresetDetail.PresetToken)
	}

	if spot.Speed == nil || spot.Speed.PanTilt == nil || spot.Speed.PanTilt.X != 0.5 ||
		spot.Speed.PanTilt.Y != -0.25 || spot.Speed.Zoom == nil || spot.Speed.Zoom.X != 0.125 {
		t.Errorf("spot 0 speed = %+v", spot.Speed)
	}

	if spot.StayTime != 5*time.Second {
		t.Errorf("spot 0 StayTime = %v, want 5s", spot.StayTime)
	}

	pos := tour.TourSpots[1].PresetDetail.PTZPosition
	if pos == nil || pos.PanTilt == nil || pos.PanTilt.X != 10 || pos.PanTilt.Y != 20 ||
		pos.Zoom == nil || pos.Zoom.X != 1.5 {
		t.Errorf("spot 1 position = %+v", pos)
	}

	home := tour.TourSpots[2].PresetDetail.Home
	if home == nil || !*home {
		t.Errorf("spot 2 Home = %v, want true", home)
	}
}

func TestGetPresetTourParses(t *testing.T) {
	svc := New(testutil.NewFakeCaller("http://fake/ptz", func(action, reqXML string) (string, error) {
		if action != "tptz:GetPresetTour" {
			return "", errors.New("unexpected action " + action)
		}

		for _, want := range []string{
			"<tptz:ProfileToken>profile-1</tptz:ProfileToken>",
			"<tptz:PresetTourToken>tour-1</tptz:PresetTourToken>",
		} {
			if !strings.Contains(reqXML, want) {
				t.Errorf("request missing %q:\n%s", want, reqXML)
			}
		}

		return `<GetPresetTourResponse>
			<PresetTour token="tour-1"><Name>Night</Name><Status><State>Idle</State></Status><AutoStart>false</AutoStart><StartingCondition/></PresetTour>
		</GetPresetTourResponse>`, nil
	}))

	tour, err := svc.GetPresetTour(context.Background(), "profile-1", "tour-1")
	if err != nil {
		t.Fatalf("GetPresetTour: %v", err)
	}

	if tour.Token != "tour-1" || tour.Name != "Night" || tour.Status.State != PresetTourStateIdle {
		t.Errorf("tour = %+v", tour)
	}
}

func TestGetPresetTourOptionsParses(t *testing.T) {
	var bodies []string

	svc := New(testutil.NewFakeCaller("http://fake/ptz", func(action, reqXML string) (string, error) {
		if action != "tptz:GetPresetTourOptions" {
			return "", errors.New("unexpected action " + action)
		}

		bodies = append(bodies, reqXML)

		return presetTourOptionsResponse, nil
	}))

	opts, err := svc.GetPresetTourOptions(context.Background(), "profile-1", "")
	if err != nil {
		t.Fatalf("GetPresetTourOptions: %v", err)
	}

	if strings.Contains(bodies[0], "PresetTourToken") {
		t.Errorf("empty tour token must be omitted:\n%s", bodies[0])
	}

	if _, err := svc.GetPresetTourOptions(context.Background(), "profile-1", "tour-1"); err != nil {
		t.Fatalf("GetPresetTourOptions(tour): %v", err)
	}

	if !strings.Contains(bodies[1], "<tptz:PresetTourToken>tour-1</tptz:PresetTourToken>") {
		t.Errorf("explicit tour token missing:\n%s", bodies[1])
	}

	if !opts.AutoStart {
		t.Error("AutoStart = false, want true")
	}

	rt := opts.StartingCondition.RecurringTime
	if rt == nil || rt.Min != 1 || rt.Max != 5 {
		t.Errorf("RecurringTime = %+v, want [1,5]", rt)
	}

	rd := opts.StartingCondition.RecurringDuration
	if rd == nil || rd.Min != 10*time.Second || rd.Max != time.Minute {
		t.Errorf("RecurringDuration = %+v, want [10s,1m]", rd)
	}

	if len(opts.StartingCondition.Directions) != 2 ||
		opts.StartingCondition.Directions[0] != PresetTourDirectionForward ||
		opts.StartingCondition.Directions[1] != PresetTourDirectionBackward {
		t.Errorf("Directions = %+v", opts.StartingCondition.Directions)
	}

	detail := opts.TourSpot.PresetDetail
	if len(detail.PresetTokens) != 2 || detail.PresetTokens[0] != "preset-1" || detail.PresetTokens[1] != "preset-2" {
		t.Errorf("PresetTokens = %+v", detail.PresetTokens)
	}

	if detail.Home == nil || !*detail.Home {
		t.Errorf("Home = %v, want true", detail.Home)
	}

	if detail.PanTiltPositionSpace == nil || detail.PanTiltPositionSpace.XRange == nil ||
		detail.PanTiltPositionSpace.XRange.Max != 1 || detail.PanTiltPositionSpace.YRange.Min != -2 {
		t.Errorf("PanTiltPositionSpace = %+v", detail.PanTiltPositionSpace)
	}

	if detail.ZoomPositionSpace == nil || detail.ZoomPositionSpace.XRange == nil ||
		detail.ZoomPositionSpace.XRange.Max != 1 {
		t.Errorf("ZoomPositionSpace = %+v", detail.ZoomPositionSpace)
	}

	stay := opts.TourSpot.StayTime
	if stay == nil || stay.Min != time.Second || stay.Max != 10*time.Second {
		t.Errorf("StayTime = %+v, want [1s,10s]", stay)
	}
}

func TestCreatePresetTourReturnsToken(t *testing.T) {
	svc := New(testutil.NewFakeCaller("http://fake/ptz", func(action, reqXML string) (string, error) {
		if action != "tptz:CreatePresetTour" {
			return "", errors.New("unexpected action " + action)
		}

		if !strings.Contains(reqXML, "<tptz:ProfileToken>profile-1</tptz:ProfileToken>") {
			t.Errorf("request missing profile token:\n%s", reqXML)
		}

		return `<CreatePresetTourResponse><PresetTourToken>tour-9</PresetTourToken></CreatePresetTourResponse>`, nil
	}))

	token, err := svc.CreatePresetTour(context.Background(), "profile-1")
	if err != nil {
		t.Fatalf("CreatePresetTour: %v", err)
	}

	if token != "tour-9" {
		t.Errorf("token = %q, want tour-9", token)
	}
}

func TestModifyPresetTourEncodesTourInSchemaNamespaces(t *testing.T) {
	recurring := 2
	home := true

	tour := &PresetTour{
		Token:     "tour-1",
		Name:      "Night",
		AutoStart: true,
		StartingCondition: PresetTourStartingCondition{
			RecurringTime:     &recurring,
			RecurringDuration: 45 * time.Second,
			Direction:         PresetTourDirectionForward,
			RandomPresetOrder: true,
		},
		TourSpots: []PresetTourSpot{
			{
				PresetDetail: PresetTourPresetDetail{PresetToken: "preset-1"},
				Speed: &PTZSpeed{
					PanTilt: &Vector2D{X: 0.5, Y: 0.25},
					Zoom:    &Vector1D{X: 0.5},
				},
				StayTime: 3 * time.Second,
			},
			{
				PresetDetail: PresetTourPresetDetail{
					PTZPosition: &PTZVector{PanTilt: &Vector2D{X: 1, Y: 2}},
				},
			},
			{
				PresetDetail: PresetTourPresetDetail{Home: &home},
			},
		},
	}

	var body string

	svc := New(testutil.NewFakeCaller("http://fake/ptz", func(action, reqXML string) (string, error) {
		if action != "tptz:ModifyPresetTour" {
			return "", errors.New("unexpected action " + action)
		}

		body = reqXML

		return "<ModifyPresetTourResponse/>", nil
	}))

	if err := svc.ModifyPresetTour(context.Background(), "profile-1", tour); err != nil {
		t.Fatalf("ModifyPresetTour: %v", err)
	}

	for _, want := range []string{
		`xmlns:tptz="http://www.onvif.org/ver20/ptz/wsdl"`,
		`xmlns:tt="http://www.onvif.org/ver10/schema"`,
		"<tptz:ProfileToken>profile-1</tptz:ProfileToken>",
		`<tptz:PresetTour token="tour-1">`,
		"<tt:Name>Night</tt:Name>",
		"<tt:Status><tt:State>Idle</tt:State></tt:Status>",
		"<tt:AutoStart>true</tt:AutoStart>",
		`<tt:StartingCondition RandomPresetOrder="true">`,
		"<tt:RecurringTime>2</tt:RecurringTime>",
		"<tt:RecurringDuration>PT45S</tt:RecurringDuration>",
		"<tt:Direction>Forward</tt:Direction>",
		"<tt:PresetDetail><tt:PresetToken>preset-1</tt:PresetToken></tt:PresetDetail>",
		`<tt:Speed><tt:PanTilt x="0.5" y="0.25"></tt:PanTilt><tt:Zoom x="0.5"></tt:Zoom></tt:Speed>`,
		"<tt:StayTime>PT3S</tt:StayTime>",
		"<tt:PTZPosition><tt:PanTilt x=\"1\" y=\"2\"></tt:PanTilt></tt:PTZPosition>",
		"<tt:Home>true</tt:Home>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("request missing %q:\n%s", want, body)
		}
	}

	// Namespace-strict decode: the PresetTour wrapper is a tptz element
	// and its schema-typed children resolve to ver10/schema.
	type nsTour struct {
		Token string `xml:"token,attr"`
		Name  string `xml:"http://www.onvif.org/ver10/schema Name"`
		Auto  bool   `xml:"http://www.onvif.org/ver10/schema AutoStart"`
		Cond  struct {
			Recurring int    `xml:"http://www.onvif.org/ver10/schema RecurringTime"`
			Direction string `xml:"http://www.onvif.org/ver10/schema Direction"`
			Random    bool   `xml:"RandomPresetOrder,attr"`
		} `xml:"http://www.onvif.org/ver10/schema StartingCondition"`
		Spots []struct {
			Detail struct {
				PresetToken string `xml:"http://www.onvif.org/ver10/schema PresetToken"`
				Home        *bool  `xml:"http://www.onvif.org/ver10/schema Home"`
			} `xml:"http://www.onvif.org/ver10/schema PresetDetail"`
		} `xml:"http://www.onvif.org/ver10/schema TourSpot"`
	}
	type nsModify struct {
		XMLName      xml.Name `xml:"http://www.onvif.org/ver20/ptz/wsdl ModifyPresetTour"`
		ProfileToken string   `xml:"http://www.onvif.org/ver20/ptz/wsdl ProfileToken"`
		Tour         nsTour   `xml:"http://www.onvif.org/ver20/ptz/wsdl PresetTour"`
	}

	var got nsModify
	if err := xml.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("decode request: %v\n%s", err, body)
	}

	if got.ProfileToken != "profile-1" || got.Tour.Token != "tour-1" || got.Tour.Name != "Night" ||
		!got.Tour.Auto || got.Tour.Cond.Recurring != 2 || got.Tour.Cond.Direction != "Forward" ||
		!got.Tour.Cond.Random {
		t.Errorf("namespace-strict decode mismatch: %+v", got)
	}

	if len(got.Tour.Spots) != 3 || got.Tour.Spots[0].Detail.PresetToken != "preset-1" ||
		got.Tour.Spots[2].Detail.Home == nil || !*got.Tour.Spots[2].Detail.Home {
		t.Errorf("spots mismatch: %+v", got.Tour.Spots)
	}
}

func TestOperateAndRemovePresetTourEncode(t *testing.T) {
	var bodies []string

	svc := New(testutil.NewFakeCaller("http://fake/ptz", func(action, reqXML string) (string, error) {
		bodies = append(bodies, action+"\x00"+reqXML)

		return "<Response/>", nil
	}))

	if err := svc.OperatePresetTour(context.Background(), "profile-1", "tour-1", PresetTourOperationStart); err != nil {
		t.Fatalf("OperatePresetTour: %v", err)
	}

	if err := svc.RemovePresetTour(context.Background(), "profile-1", "tour-1"); err != nil {
		t.Fatalf("RemovePresetTour: %v", err)
	}

	if !strings.HasPrefix(bodies[0], "tptz:OperatePresetTour\x00") {
		t.Fatalf("action 0 = %q", bodies[0])
	}

	for _, want := range []string{
		"<tptz:ProfileToken>profile-1</tptz:ProfileToken>",
		"<tptz:PresetTourToken>tour-1</tptz:PresetTourToken>",
		"<tptz:Operation>Start</tptz:Operation>",
	} {
		if !strings.Contains(bodies[0], want) {
			t.Errorf("OperatePresetTour missing %q:\n%s", want, bodies[0])
		}
	}

	if !strings.HasPrefix(bodies[1], "tptz:RemovePresetTour\x00") {
		t.Fatalf("action 1 = %q", bodies[1])
	}

	if strings.Contains(bodies[1], "<tptz:Operation>") {
		t.Errorf("RemovePresetTour must not carry Operation:\n%s", bodies[1])
	}

	if !strings.Contains(bodies[1], "<tptz:PresetTourToken>tour-1</tptz:PresetTourToken>") {
		t.Errorf("RemovePresetTour missing tour token:\n%s", bodies[1])
	}
}

func TestGetNodesParsesSupportedPresetTour(t *testing.T) {
	svc := New(testutil.NewFakeCaller("http://fake/ptz", func(action, _ string) (string, error) {
		if action != "tptz:GetNodes" {
			return "", errors.New("unexpected action " + action)
		}

		return `<GetNodesResponse><PTZNode token="n1"><Name>Node</Name><SupportedPTZSpaces/><MaximumNumberOfPresets>8</MaximumNumberOfPresets><HomeSupported>true</HomeSupported><Extension><SupportedPresetTour><MaximumNumberOfPresetTours>2</MaximumNumberOfPresetTours><PTZPresetTourOperation>Start</PTZPresetTourOperation><PTZPresetTourOperation>Stop</PTZPresetTourOperation></SupportedPresetTour></Extension></PTZNode></GetNodesResponse>`, nil
	}))

	nodes, err := svc.GetNodes(context.Background())
	if err != nil {
		t.Fatalf("GetNodes: %v", err)
	}

	if len(nodes) != 1 || nodes[0].SupportedPresetTour == nil {
		t.Fatalf("SupportedPresetTour missing: %+v", nodes)
	}

	sup := nodes[0].SupportedPresetTour
	if sup.MaximumNumberOfPresetTours != 2 {
		t.Errorf("MaximumNumberOfPresetTours = %d, want 2", sup.MaximumNumberOfPresetTours)
	}

	if len(sup.Operations) != 2 || sup.Operations[0] != PresetTourOperationStart ||
		sup.Operations[1] != PresetTourOperationStop {
		t.Errorf("Operations = %+v", sup.Operations)
	}
}

func TestPresetTourOpsNotSupportedWithoutEndpoint(t *testing.T) {
	svc := New(testutil.NewFakeCaller("", func(string, string) (string, error) { return "", nil }))

	ctx := context.Background()

	if _, err := svc.GetPresetTours(ctx, "p"); !errors.Is(err, types.ErrServiceNotSupported) {
		t.Errorf("GetPresetTours error = %v", err)
	}

	if _, err := svc.GetPresetTour(ctx, "p", "t"); !errors.Is(err, types.ErrServiceNotSupported) {
		t.Errorf("GetPresetTour error = %v", err)
	}

	if _, err := svc.GetPresetTourOptions(ctx, "p", ""); !errors.Is(err, types.ErrServiceNotSupported) {
		t.Errorf("GetPresetTourOptions error = %v", err)
	}

	if _, err := svc.CreatePresetTour(ctx, "p"); !errors.Is(err, types.ErrServiceNotSupported) {
		t.Errorf("CreatePresetTour error = %v", err)
	}

	if err := svc.ModifyPresetTour(ctx, "p", &PresetTour{}); !errors.Is(err, types.ErrServiceNotSupported) {
		t.Errorf("ModifyPresetTour error = %v", err)
	}

	if err := svc.OperatePresetTour(ctx, "p", "t", PresetTourOperationStart); !errors.Is(err, types.ErrServiceNotSupported) {
		t.Errorf("OperatePresetTour error = %v", err)
	}

	if err := svc.RemovePresetTour(ctx, "p", "t"); !errors.Is(err, types.ErrServiceNotSupported) {
		t.Errorf("RemovePresetTour error = %v", err)
	}
}

func TestPresetTourValidation(t *testing.T) {
	svc := New(testutil.NewFakeCaller("http://fake/ptz", func(string, string) (string, error) {
		t.Error("invalid arguments must not reach the device")

		return "<Response/>", nil
	}))

	ctx := context.Background()
	home := true

	if err := svc.ModifyPresetTour(ctx, "profile-1", nil); !errors.Is(err, types.ErrInvalidParameter) {
		t.Errorf("nil tour error = %v, want ErrInvalidParameter", err)
	}

	if err := svc.ModifyPresetTour(ctx, "profile-1", &PresetTour{}); !errors.Is(err, types.ErrInvalidParameter) {
		t.Errorf("empty token error = %v, want ErrInvalidParameter", err)
	}

	for name, detail := range map[string]PresetTourPresetDetail{
		"empty":  {},
		"double": {PresetToken: "p", Home: &home},
	} {
		tour := &PresetTour{Token: "tour-1", TourSpots: []PresetTourSpot{{PresetDetail: detail}}}
		if err := svc.ModifyPresetTour(ctx, "profile-1", tour); !errors.Is(err, types.ErrInvalidParameter) {
			t.Errorf("%s preset detail error = %v, want ErrInvalidParameter", name, err)
		}
	}

	if err := svc.OperatePresetTour(ctx, "profile-1", "tour-1", ""); !errors.Is(err, types.ErrInvalidParameter) {
		t.Errorf("empty operation error = %v, want ErrInvalidParameter", err)
	}
}

package ptz

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/mickeyzzc/onvif-go/v2/internal/api"
	"github.com/mickeyzzc/onvif-go/v2/types"
)

// Issue #190: PresetTour service support (GetPresetTours / GetPresetTour /
// GetPresetTourOptions / CreatePresetTour / ModifyPresetTour /
// OperatePresetTour / RemovePresetTour).

type ptzPanTiltIn struct {
	X     float64 `xml:"x,attr"`
	Y     float64 `xml:"y,attr"`
	Space string  `xml:"space,attr"`
}

type ptzZoomIn struct {
	X     float64 `xml:"x,attr"`
	Space string  `xml:"space,attr"`
}

type ptzVectorIn struct {
	PanTilt *ptzPanTiltIn `xml:"PanTilt"`
	Zoom    *ptzZoomIn    `xml:"Zoom"`
}

type presetTourPresetDetailIn struct {
	PresetToken string       `xml:"PresetToken"`
	Home        *bool        `xml:"Home"`
	PTZPosition *ptzVectorIn `xml:"PTZPosition"`
}

type presetTourSpotIn struct {
	PresetDetail presetTourPresetDetailIn `xml:"PresetDetail"`
	Speed        *ptzVectorIn             `xml:"Speed"`
	StayTime     string                   `xml:"StayTime"`
}

type presetTourIn struct {
	Token  string `xml:"token,attr"`
	Name   string `xml:"Name"`
	Status struct {
		State           PresetTourState   `xml:"State"`
		CurrentTourSpot *presetTourSpotIn `xml:"CurrentTourSpot"`
	} `xml:"Status"`
	AutoStart         bool `xml:"AutoStart"`
	StartingCondition struct {
		RecurringTime     *int                `xml:"RecurringTime"`
		RecurringDuration string              `xml:"RecurringDuration"`
		Direction         PresetTourDirection `xml:"Direction"`
		RandomPresetOrder bool                `xml:"RandomPresetOrder,attr"`
	} `xml:"StartingCondition"`
	TourSpots []presetTourSpotIn `xml:"TourSpot"`
}

type durationRangeIn struct {
	Min string `xml:"Min"`
	Max string `xml:"Max"`
}

type tourSpace2DIn struct {
	URI    string            `xml:"URI"`
	XRange *types.FloatRange `xml:"XRange"`
	YRange *types.FloatRange `xml:"YRange"`
}

type tourSpace1DIn struct {
	URI    string            `xml:"URI"`
	XRange *types.FloatRange `xml:"XRange"`
}

func parsePTZVectorIn(in *ptzVectorIn) *PTZVector {
	if in == nil {
		return nil
	}

	out := &PTZVector{}
	if in.PanTilt != nil {
		out.PanTilt = &Vector2D{X: in.PanTilt.X, Y: in.PanTilt.Y, Space: in.PanTilt.Space}
	}
	if in.Zoom != nil {
		out.Zoom = &Vector1D{X: in.Zoom.X, Space: in.Zoom.Space}
	}

	return out
}

func parsePTZSpeedIn(in *ptzVectorIn) *PTZSpeed {
	if in == nil {
		return nil
	}

	out := &PTZSpeed{}
	if in.PanTilt != nil {
		out.PanTilt = &Vector2D{X: in.PanTilt.X, Y: in.PanTilt.Y, Space: in.PanTilt.Space}
	}
	if in.Zoom != nil {
		out.Zoom = &Vector1D{X: in.Zoom.X, Space: in.Zoom.Space}
	}

	return out
}

func parsePresetTourSpot(in presetTourSpotIn) PresetTourSpot {
	return PresetTourSpot{
		PresetDetail: PresetTourPresetDetail{
			PresetToken: in.PresetDetail.PresetToken,
			Home:        in.PresetDetail.Home,
			PTZPosition: parsePTZVectorIn(in.PresetDetail.PTZPosition),
		},
		Speed:    parsePTZSpeedIn(in.Speed),
		StayTime: parseXsDuration(in.StayTime),
	}
}

func parsePresetTour(in presetTourIn) *PresetTour {
	out := &PresetTour{
		Token:     in.Token,
		Name:      in.Name,
		AutoStart: in.AutoStart,
		Status: PresetTourStatus{
			State: in.Status.State,
		},
		StartingCondition: PresetTourStartingCondition{
			RecurringTime:     in.StartingCondition.RecurringTime,
			RecurringDuration: parseXsDuration(in.StartingCondition.RecurringDuration),
			Direction:         in.StartingCondition.Direction,
			RandomPresetOrder: in.StartingCondition.RandomPresetOrder,
		},
	}

	if in.Status.CurrentTourSpot != nil {
		spot := parsePresetTourSpot(*in.Status.CurrentTourSpot)
		out.Status.CurrentTourSpot = &spot
	}

	if in.TourSpots != nil {
		out.TourSpots = make([]PresetTourSpot, len(in.TourSpots))
		for i, spot := range in.TourSpots {
			out.TourSpots[i] = parsePresetTourSpot(spot)
		}
	}

	return out
}

func parseDurationRange(in *durationRangeIn) *DurationRange {
	if in == nil {
		return nil
	}

	return &DurationRange{
		Min: parseXsDuration(in.Min),
		Max: parseXsDuration(in.Max),
	}
}

// GetPresetTours lists the preset tours configured for a media profile.
// Devices without PresetTour support answer with a SOAP fault (or omit the
// endpoint); callers should fall back to preset-recall orchestration.
func (s *Service) GetPresetTours(ctx context.Context, profileToken string) ([]*PresetTour, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetPresetTours struct {
		XMLName      xml.Name `xml:"tptz:GetPresetTours"`
		Xmlns        string   `xml:"xmlns:tptz,attr"`
		ProfileToken string   `xml:"tptz:ProfileToken"`
	}

	type GetPresetToursResponse struct {
		XMLName xml.Name       `xml:"GetPresetToursResponse"`
		Tours   []presetTourIn `xml:"PresetTour"`
	}

	req := GetPresetTours{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
	}

	var resp GetPresetToursResponse
	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetPresetTours failed: %w", err)
	}

	tours := make([]*PresetTour, len(resp.Tours))
	for i, tour := range resp.Tours {
		tours[i] = parsePresetTour(tour)
	}

	return tours, nil
}

// GetPresetTour retrieves one preset tour including its runtime status.
func (s *Service) GetPresetTour(ctx context.Context, profileToken, tourToken string) (*PresetTour, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetPresetTour struct {
		XMLName         xml.Name `xml:"tptz:GetPresetTour"`
		Xmlns           string   `xml:"xmlns:tptz,attr"`
		ProfileToken    string   `xml:"tptz:ProfileToken"`
		PresetTourToken string   `xml:"tptz:PresetTourToken"`
	}

	type GetPresetTourResponse struct {
		XMLName xml.Name     `xml:"GetPresetTourResponse"`
		Tour    presetTourIn `xml:"PresetTour"`
	}

	req := GetPresetTour{
		Xmlns:           Namespace,
		ProfileToken:    profileToken,
		PresetTourToken: tourToken,
	}

	var resp GetPresetTourResponse
	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetPresetTour failed: %w", err)
	}

	return parsePresetTour(resp.Tour), nil
}

// GetPresetTourOptions retrieves the supported preset-tour options for a
// profile. Pass an empty tourToken to query defaults for a new tour.
func (s *Service) GetPresetTourOptions(ctx context.Context, profileToken, tourToken string) (*PresetTourOptions, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetPresetTourOptions struct {
		XMLName         xml.Name `xml:"tptz:GetPresetTourOptions"`
		Xmlns           string   `xml:"xmlns:tptz,attr"`
		ProfileToken    string   `xml:"tptz:ProfileToken"`
		PresetTourToken *string  `xml:"tptz:PresetTourToken,omitempty"`
	}

	type GetPresetTourOptionsResponse struct {
		XMLName xml.Name `xml:"GetPresetTourOptionsResponse"`
		Options struct {
			AutoStart         bool `xml:"AutoStart"`
			StartingCondition struct {
				RecurringTime     *types.IntRange       `xml:"RecurringTime"`
				RecurringDuration *durationRangeIn      `xml:"RecurringDuration"`
				Directions        []PresetTourDirection `xml:"Direction"`
			} `xml:"StartingCondition"`
			TourSpot struct {
				PresetDetail struct {
					PresetToken          []string       `xml:"PresetToken"`
					Home                 *bool          `xml:"Home"`
					PanTiltPositionSpace *tourSpace2DIn `xml:"PanTiltPositionSpace"`
					ZoomPositionSpace    *tourSpace1DIn `xml:"ZoomPositionSpace"`
				} `xml:"PresetDetail"`
				StayTime *durationRangeIn `xml:"StayTime"`
			} `xml:"TourSpot"`
		} `xml:"Options"`
	}

	req := GetPresetTourOptions{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
	}
	if tourToken != "" {
		req.PresetTourToken = &tourToken
	}

	var resp GetPresetTourOptionsResponse
	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetPresetTourOptions failed: %w", err)
	}

	opts := &PresetTourOptions{
		AutoStart: resp.Options.AutoStart,
		StartingCondition: PresetTourStartingConditionOptions{
			RecurringTime:     resp.Options.StartingCondition.RecurringTime,
			RecurringDuration: parseDurationRange(resp.Options.StartingCondition.RecurringDuration),
			Directions:        resp.Options.StartingCondition.Directions,
		},
		TourSpot: PresetTourSpotOptions{
			PresetDetail: PresetTourPresetDetailOptions{
				PresetTokens: resp.Options.TourSpot.PresetDetail.PresetToken,
				Home:         resp.Options.TourSpot.PresetDetail.Home,
			},
			StayTime: parseDurationRange(resp.Options.TourSpot.StayTime),
		},
	}

	if sp := resp.Options.TourSpot.PresetDetail.PanTiltPositionSpace; sp != nil {
		opts.TourSpot.PresetDetail.PanTiltPositionSpace = &Space2DDescription{
			URI:    sp.URI,
			XRange: sp.XRange,
			YRange: sp.YRange,
		}
	}
	if sp := resp.Options.TourSpot.PresetDetail.ZoomPositionSpace; sp != nil {
		opts.TourSpot.PresetDetail.ZoomPositionSpace = &Space1DDescription{
			URI:    sp.URI,
			XRange: sp.XRange,
		}
	}

	return opts, nil
}

// CreatePresetTour creates an empty preset tour on the profile and returns
// its token. Configure it with ModifyPresetTour, then start it with
// OperatePresetTour.
func (s *Service) CreatePresetTour(ctx context.Context, profileToken string) (string, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return "", types.ErrServiceNotSupported
	}

	type CreatePresetTour struct {
		XMLName      xml.Name `xml:"tptz:CreatePresetTour"`
		Xmlns        string   `xml:"xmlns:tptz,attr"`
		ProfileToken string   `xml:"tptz:ProfileToken"`
	}

	type CreatePresetTourResponse struct {
		XMLName     xml.Name `xml:"CreatePresetTourResponse"`
		PresetToken string   `xml:"PresetTourToken"`
	}

	req := CreatePresetTour{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
	}

	var resp CreatePresetTourResponse
	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return "", fmt.Errorf("CreatePresetTour failed: %w", err)
	}

	return resp.PresetToken, nil
}

type presetTourPresetDetailOut struct {
	PresetToken string        `xml:"tt:PresetToken,omitempty"`
	Home        *bool         `xml:"tt:Home,omitempty"`
	PTZPosition *ptzVectorXML `xml:"tt:PTZPosition,omitempty"`
}

type presetTourSpotOut struct {
	PresetDetail presetTourPresetDetailOut `xml:"tt:PresetDetail"`
	Speed        *ptzSpeedXML              `xml:"tt:Speed,omitempty"`
	StayTime     string                    `xml:"tt:StayTime,omitempty"`
}

type presetTourStartingConditionOut struct {
	RecurringTime     *int                `xml:"tt:RecurringTime,omitempty"`
	RecurringDuration string              `xml:"tt:RecurringDuration,omitempty"`
	Direction         PresetTourDirection `xml:"tt:Direction,omitempty"`
	RandomPresetOrder bool                `xml:"RandomPresetOrder,attr,omitempty"`
}

type presetTourStatusOut struct {
	State PresetTourState `xml:"tt:State"`
}

type presetTourOut struct {
	Token             string                         `xml:"token,attr,omitempty"`
	Name              string                         `xml:"tt:Name,omitempty"`
	Status            presetTourStatusOut            `xml:"tt:Status"`
	AutoStart         bool                           `xml:"tt:AutoStart"`
	StartingCondition presetTourStartingConditionOut `xml:"tt:StartingCondition"`
	TourSpots         []presetTourSpotOut            `xml:"tt:TourSpot,omitempty"`
}

func convertPresetTourOut(tour *PresetTour) (*presetTourOut, error) {
	if tour == nil {
		return nil, fmt.Errorf("ModifyPresetTour: %w: tour is required", types.ErrInvalidParameter)
	}
	if tour.Token == "" {
		return nil, fmt.Errorf("ModifyPresetTour: %w: tour token is required", types.ErrInvalidParameter)
	}

	out := &presetTourOut{
		Token:     tour.Token,
		Name:      tour.Name,
		AutoStart: tour.AutoStart,
		Status: presetTourStatusOut{
			State: tour.Status.State,
		},
		StartingCondition: presetTourStartingConditionOut{
			RecurringTime:     tour.StartingCondition.RecurringTime,
			Direction:         tour.StartingCondition.Direction,
			RandomPresetOrder: tour.StartingCondition.RandomPresetOrder,
		},
	}

	// Status is read-only; the schema still requires the element, so an
	// unset state is sent as Idle rather than an empty enum value.
	if out.Status.State == "" {
		out.Status.State = PresetTourStateIdle
	}

	if tour.StartingCondition.RecurringDuration > 0 {
		out.StartingCondition.RecurringDuration = formatXsDuration(tour.StartingCondition.RecurringDuration)
	}

	if len(tour.TourSpots) > 0 {
		out.TourSpots = make([]presetTourSpotOut, len(tour.TourSpots))
		for i, spot := range tour.TourSpots {
			detail, err := convertPresetDetailOut(spot.PresetDetail)
			if err != nil {
				return nil, fmt.Errorf("ModifyPresetTour: spot %d: %w", i, err)
			}

			spotOut := presetTourSpotOut{
				PresetDetail: *detail,
				Speed:        convertToPTZSpeedXML(spot.Speed),
			}
			if spot.StayTime > 0 {
				spotOut.StayTime = formatXsDuration(spot.StayTime)
			}
			out.TourSpots[i] = spotOut
		}
	}

	return out, nil
}

func convertPresetDetailOut(detail PresetTourPresetDetail) (*presetTourPresetDetailOut, error) {
	set := 0
	if detail.PresetToken != "" {
		set++
	}
	if detail.Home != nil {
		set++
	}
	if detail.PTZPosition != nil {
		set++
	}

	if set != 1 {
		return nil, fmt.Errorf("%w: preset detail must set exactly one of PresetToken, Home or PTZPosition (got %d)", types.ErrInvalidParameter, set)
	}

	out := &presetTourPresetDetailOut{}
	switch {
	case detail.PresetToken != "":
		out.PresetToken = detail.PresetToken
	case detail.Home != nil:
		out.Home = detail.Home
	default:
		out.PTZPosition = convertToPTZVectorXML(detail.PTZPosition)
	}

	return out, nil
}

// ModifyPresetTour replaces a tour's name, starting condition and spots.
// The tour token identifies the tour; Status is read-only on the device.
func (s *Service) ModifyPresetTour(ctx context.Context, profileToken string, tour *PresetTour) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	tourOut, err := convertPresetTourOut(tour)
	if err != nil {
		return err
	}

	type ModifyPresetTour struct {
		XMLName      xml.Name      `xml:"tptz:ModifyPresetTour"`
		Xmlns        string        `xml:"xmlns:tptz,attr"`
		XmlnsTT      string        `xml:"xmlns:tt,attr"`
		ProfileToken string        `xml:"tptz:ProfileToken"`
		Tour         presetTourOut `xml:"tptz:PresetTour"`
	}

	req := ModifyPresetTour{
		Xmlns:        Namespace,
		XmlnsTT:      schemaNamespace,
		ProfileToken: profileToken,
		Tour:         *tourOut,
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("ModifyPresetTour failed: %w", err)
	}

	return nil
}

// OperatePresetTour starts, stops or pauses a preset tour.
func (s *Service) OperatePresetTour(ctx context.Context, profileToken, tourToken string, operation PresetTourOperation) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}
	if operation == "" {
		return fmt.Errorf("OperatePresetTour: %w: operation is required", types.ErrInvalidParameter)
	}

	type OperatePresetTour struct {
		XMLName         xml.Name            `xml:"tptz:OperatePresetTour"`
		Xmlns           string              `xml:"xmlns:tptz,attr"`
		ProfileToken    string              `xml:"tptz:ProfileToken"`
		PresetTourToken string              `xml:"tptz:PresetTourToken"`
		Operation       PresetTourOperation `xml:"tptz:Operation"`
	}

	req := OperatePresetTour{
		Xmlns:           Namespace,
		ProfileToken:    profileToken,
		PresetTourToken: tourToken,
		Operation:       operation,
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("OperatePresetTour failed: %w", err)
	}

	return nil
}

// RemovePresetTour deletes a preset tour from the profile.
func (s *Service) RemovePresetTour(ctx context.Context, profileToken, tourToken string) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type RemovePresetTour struct {
		XMLName         xml.Name `xml:"tptz:RemovePresetTour"`
		Xmlns           string   `xml:"xmlns:tptz,attr"`
		ProfileToken    string   `xml:"tptz:ProfileToken"`
		PresetTourToken string   `xml:"tptz:PresetTourToken"`
	}

	req := RemovePresetTour{
		Xmlns:           Namespace,
		ProfileToken:    profileToken,
		PresetTourToken: tourToken,
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("RemovePresetTour failed: %w", err)
	}

	return nil
}

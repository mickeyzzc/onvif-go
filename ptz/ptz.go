package ptz

import (
	"context"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mickeyzzc/onvif-go/v2/internal/api"
	"github.com/mickeyzzc/onvif-go/v2/types"
)

// PTZ service namespace.
const Namespace = "http://www.onvif.org/ver20/ptz/wsdl"

// schemaNamespace is the ONVIF common schema namespace. Vector children
// (PanTilt/Zoom) live here, not in the PTZ service namespace (#90).
const schemaNamespace = "http://www.onvif.org/ver10/schema"

// ptzPanTiltXML is a shared type for PTZ pan/tilt XML serialization.
type ptzPanTiltXML struct {
	X     float64 `xml:"x,attr"`
	Y     float64 `xml:"y,attr"`
	Space string  `xml:"space,attr,omitempty"`
}

// ptzZoomXML is a shared type for PTZ zoom XML serialization.
type ptzZoomXML struct {
	X     float64 `xml:"x,attr"`
	Space string  `xml:"space,attr,omitempty"`
}

// ptzVectorXML is a shared type for PTZ position/velocity XML serialization.
type ptzVectorXML struct {
	PanTilt *ptzPanTiltXML `xml:"tt:PanTilt,omitempty"`
	Zoom    *ptzZoomXML    `xml:"tt:Zoom,omitempty"`
}

// ptzSpeedXML is a shared type for PTZ speed XML serialization.
type ptzSpeedXML struct {
	PanTilt *ptzPanTiltXML `xml:"tt:PanTilt,omitempty"`
	Zoom    *ptzZoomXML    `xml:"tt:Zoom,omitempty"`
}

// convertToPTZVectorXML converts PTZVector to XML struct.
func convertToPTZVectorXML(v *PTZVector) *ptzVectorXML {
	if v == nil {
		return nil
	}
	result := &ptzVectorXML{}
	if v.PanTilt != nil {
		result.PanTilt = &ptzPanTiltXML{X: v.PanTilt.X, Y: v.PanTilt.Y, Space: v.PanTilt.Space}
	}
	if v.Zoom != nil {
		result.Zoom = &ptzZoomXML{X: v.Zoom.X, Space: v.Zoom.Space}
	}

	return result
}

// convertToPTZSpeedXML converts PTZSpeed to XML struct.
func convertToPTZSpeedXML(s *PTZSpeed) *ptzSpeedXML {
	if s == nil {
		return nil
	}
	result := &ptzSpeedXML{}
	if s.PanTilt != nil {
		result.PanTilt = &ptzPanTiltXML{X: s.PanTilt.X, Y: s.PanTilt.Y, Space: s.PanTilt.Space}
	}
	if s.Zoom != nil {
		result.Zoom = &ptzZoomXML{X: s.Zoom.X, Space: s.Zoom.Space}
	}

	return result
}

func (s *Service) ContinuousMove(ctx context.Context, profileToken string, velocity *PTZSpeed, timeout *string) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type ContinuousMove struct {
		XMLName      xml.Name     `xml:"tptz:ContinuousMove"`
		Xmlns        string       `xml:"xmlns:tptz,attr"`
		XmlnsTT      string       `xml:"xmlns:tt,attr"`
		ProfileToken string       `xml:"tptz:ProfileToken"`
		Velocity     *ptzSpeedXML `xml:"tptz:Velocity"`
		Timeout      *string      `xml:"tptz:Timeout,omitempty"`
	}

	req := ContinuousMove{
		Xmlns:        Namespace,
		XmlnsTT:      schemaNamespace,
		ProfileToken: profileToken,
		Velocity:     convertToPTZSpeedXML(velocity),
		Timeout:      timeout,
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("ContinuousMove failed: %w", err)
	}

	return nil
}

// AbsoluteMove moves PTZ to an absolute position.
func (s *Service) AbsoluteMove(ctx context.Context, profileToken string, position *PTZVector, speed *PTZSpeed) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type AbsoluteMove struct {
		XMLName      xml.Name      `xml:"tptz:AbsoluteMove"`
		Xmlns        string        `xml:"xmlns:tptz,attr"`
		XmlnsTT      string        `xml:"xmlns:tt,attr"`
		ProfileToken string        `xml:"tptz:ProfileToken"`
		Position     *ptzVectorXML `xml:"tptz:Position"`
		Speed        *ptzSpeedXML  `xml:"tptz:Speed,omitempty"`
	}

	req := AbsoluteMove{
		Xmlns:        Namespace,
		XmlnsTT:      schemaNamespace,
		ProfileToken: profileToken,
		Position:     convertToPTZVectorXML(position),
		Speed:        convertToPTZSpeedXML(speed),
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("AbsoluteMove failed: %w", err)
	}

	return nil
}

// RelativeMove moves PTZ relative to current position.
func (s *Service) RelativeMove(ctx context.Context, profileToken string, translation *PTZVector, speed *PTZSpeed) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type RelativeMove struct {
		XMLName      xml.Name      `xml:"tptz:RelativeMove"`
		Xmlns        string        `xml:"xmlns:tptz,attr"`
		XmlnsTT      string        `xml:"xmlns:tt,attr"`
		ProfileToken string        `xml:"tptz:ProfileToken"`
		Translation  *ptzVectorXML `xml:"tptz:Translation"`
		Speed        *ptzSpeedXML  `xml:"tptz:Speed,omitempty"`
	}

	req := RelativeMove{
		Xmlns:        Namespace,
		XmlnsTT:      schemaNamespace,
		ProfileToken: profileToken,
		Translation:  convertToPTZVectorXML(translation),
		Speed:        convertToPTZSpeedXML(speed),
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("RelativeMove failed: %w", err)
	}

	return nil
}

// Stop stops PTZ movement.
func (s *Service) Stop(ctx context.Context, profileToken string, panTilt, zoom bool) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type Stop struct {
		XMLName      xml.Name `xml:"tptz:Stop"`
		Xmlns        string   `xml:"xmlns:tptz,attr"`
		ProfileToken string   `xml:"tptz:ProfileToken"`
		PanTilt      *bool    `xml:"tptz:PanTilt,omitempty"`
		Zoom         *bool    `xml:"tptz:Zoom,omitempty"`
	}

	req := Stop{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
	}

	if panTilt {
		req.PanTilt = &panTilt
	}
	if zoom {
		req.Zoom = &zoom
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("Stop failed: %w", err)
	}

	return nil
}

// GetStatus retrieves PTZ status.
func (s *Service) GetStatus(ctx context.Context, profileToken string) (*PTZStatus, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetStatus struct {
		XMLName      xml.Name `xml:"tptz:GetStatus"`
		Xmlns        string   `xml:"xmlns:tptz,attr"`
		ProfileToken string   `xml:"tptz:ProfileToken"`
	}

	type GetStatusResponse struct {
		XMLName   xml.Name `xml:"GetStatusResponse"`
		PTZStatus struct {
			Position *struct {
				PanTilt *struct {
					X     float64 `xml:"x,attr"`
					Y     float64 `xml:"y,attr"`
					Space string  `xml:"space,attr,omitempty"`
				} `xml:"PanTilt"`
				Zoom *struct {
					X     float64 `xml:"x,attr"`
					Space string  `xml:"space,attr,omitempty"`
				} `xml:"Zoom"`
			} `xml:"Position"`
			MoveStatus *struct {
				PanTilt string `xml:"PanTilt"`
				Zoom    string `xml:"Zoom"`
			} `xml:"MoveStatus"`
			Error   string `xml:"Error"`
			UTCTime string `xml:"UtcTime"`
		} `xml:"PTZStatus"`
	}

	req := GetStatus{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
	}

	var resp GetStatusResponse

	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetStatus failed: %w", err)
	}

	status := &PTZStatus{
		Error: resp.PTZStatus.Error,
	}

	if resp.PTZStatus.Position != nil {
		status.Position = &PTZVector{}
		if resp.PTZStatus.Position.PanTilt != nil {
			status.Position.PanTilt = &Vector2D{
				X:     resp.PTZStatus.Position.PanTilt.X,
				Y:     resp.PTZStatus.Position.PanTilt.Y,
				Space: resp.PTZStatus.Position.PanTilt.Space,
			}
		}
		if resp.PTZStatus.Position.Zoom != nil {
			status.Position.Zoom = &Vector1D{
				X:     resp.PTZStatus.Position.Zoom.X,
				Space: resp.PTZStatus.Position.Zoom.Space,
			}
		}
	}

	if resp.PTZStatus.MoveStatus != nil {
		status.MoveStatus = &PTZMoveStatus{
			PanTilt: resp.PTZStatus.MoveStatus.PanTilt,
			Zoom:    resp.PTZStatus.MoveStatus.Zoom,
		}
	}

	return status, nil
}

// GetPresets retrieves PTZ presets.
func (s *Service) GetPresets(ctx context.Context, profileToken string) ([]*PTZPreset, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetPresets struct {
		XMLName      xml.Name `xml:"tptz:GetPresets"`
		Xmlns        string   `xml:"xmlns:tptz,attr"`
		ProfileToken string   `xml:"tptz:ProfileToken"`
	}

	type GetPresetsResponse struct {
		XMLName xml.Name `xml:"GetPresetsResponse"`
		Preset  []struct {
			Token       string `xml:"token,attr"`
			Name        string `xml:"Name"`
			PTZPosition *struct {
				PanTilt *struct {
					X     float64 `xml:"x,attr"`
					Y     float64 `xml:"y,attr"`
					Space string  `xml:"space,attr,omitempty"`
				} `xml:"PanTilt"`
				Zoom *struct {
					X     float64 `xml:"x,attr"`
					Space string  `xml:"space,attr,omitempty"`
				} `xml:"Zoom"`
			} `xml:"PTZPosition"`
		} `xml:"Preset"`
	}

	req := GetPresets{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
	}

	var resp GetPresetsResponse

	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetPresets failed: %w", err)
	}

	presets := make([]*PTZPreset, len(resp.Preset))
	for i, p := range resp.Preset {
		preset := &PTZPreset{
			Token: p.Token,
			Name:  p.Name,
		}

		if p.PTZPosition != nil {
			preset.PTZPosition = &PTZVector{}
			if p.PTZPosition.PanTilt != nil {
				preset.PTZPosition.PanTilt = &Vector2D{
					X:     p.PTZPosition.PanTilt.X,
					Y:     p.PTZPosition.PanTilt.Y,
					Space: p.PTZPosition.PanTilt.Space,
				}
			}
			if p.PTZPosition.Zoom != nil {
				preset.PTZPosition.Zoom = &Vector1D{
					X:     p.PTZPosition.Zoom.X,
					Space: p.PTZPosition.Zoom.Space,
				}
			}
		}

		presets[i] = preset
	}

	return presets, nil
}

// GotoPreset moves PTZ to a preset position.
func (s *Service) GotoPreset(ctx context.Context, profileToken, presetToken string, speed *PTZSpeed) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type GotoPreset struct {
		XMLName      xml.Name     `xml:"tptz:GotoPreset"`
		Xmlns        string       `xml:"xmlns:tptz,attr"`
		XmlnsTT      string       `xml:"xmlns:tt,attr"`
		ProfileToken string       `xml:"tptz:ProfileToken"`
		PresetToken  string       `xml:"tptz:PresetToken"`
		Speed        *ptzSpeedXML `xml:"tptz:Speed,omitempty"`
	}

	req := GotoPreset{
		Xmlns:        Namespace,
		XmlnsTT:      schemaNamespace,
		ProfileToken: profileToken,
		PresetToken:  presetToken,
		Speed:        convertToPTZSpeedXML(speed),
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("GotoPreset failed: %w", err)
	}

	return nil
}

// SetPreset sets a preset position.
func (s *Service) SetPreset(ctx context.Context, profileToken, presetName, presetToken string) (string, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return "", types.ErrServiceNotSupported
	}

	type SetPreset struct {
		XMLName      xml.Name `xml:"tptz:SetPreset"`
		Xmlns        string   `xml:"xmlns:tptz,attr"`
		ProfileToken string   `xml:"tptz:ProfileToken"`
		PresetName   *string  `xml:"tptz:PresetName,omitempty"`
		PresetToken  *string  `xml:"tptz:PresetToken,omitempty"`
	}

	type SetPresetResponse struct {
		XMLName     xml.Name `xml:"SetPresetResponse"`
		PresetToken string   `xml:"PresetToken"`
	}

	req := SetPreset{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
	}

	if presetName != "" {
		req.PresetName = &presetName
	}
	if presetToken != "" {
		req.PresetToken = &presetToken
	}

	var resp SetPresetResponse

	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return "", fmt.Errorf("SetPreset failed: %w", err)
	}

	return resp.PresetToken, nil
}

// RemovePreset removes a preset.
func (s *Service) RemovePreset(ctx context.Context, profileToken, presetToken string) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type RemovePreset struct {
		XMLName      xml.Name `xml:"tptz:RemovePreset"`
		Xmlns        string   `xml:"xmlns:tptz,attr"`
		ProfileToken string   `xml:"tptz:ProfileToken"`
		PresetToken  string   `xml:"tptz:PresetToken"`
	}

	req := RemovePreset{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
		PresetToken:  presetToken,
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("RemovePreset failed: %w", err)
	}

	return nil
}

// GotoHomePosition moves PTZ to home position.
func (s *Service) GotoHomePosition(ctx context.Context, profileToken string, speed *PTZSpeed) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type GotoHomePosition struct {
		XMLName      xml.Name     `xml:"tptz:GotoHomePosition"`
		Xmlns        string       `xml:"xmlns:tptz,attr"`
		XmlnsTT      string       `xml:"xmlns:tt,attr"`
		ProfileToken string       `xml:"tptz:ProfileToken"`
		Speed        *ptzSpeedXML `xml:"tptz:Speed,omitempty"`
	}

	req := GotoHomePosition{
		Xmlns:        Namespace,
		XmlnsTT:      schemaNamespace,
		ProfileToken: profileToken,
		Speed:        convertToPTZSpeedXML(speed),
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("GotoHomePosition failed: %w", err)
	}

	return nil
}

// SetHomePosition sets the current position as home position.
func (s *Service) SetHomePosition(ctx context.Context, profileToken string) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type SetHomePosition struct {
		XMLName      xml.Name `xml:"tptz:SetHomePosition"`
		Xmlns        string   `xml:"xmlns:tptz,attr"`
		ProfileToken string   `xml:"tptz:ProfileToken"`
	}

	req := SetHomePosition{
		Xmlns:        Namespace,
		ProfileToken: profileToken,
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("SetHomePosition failed: %w", err)
	}

	return nil
}

// GetConfiguration retrieves PTZ configuration.
func (s *Service) GetConfiguration(ctx context.Context, configurationToken string) (*PTZConfiguration, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetConfiguration struct {
		XMLName               xml.Name `xml:"tptz:GetConfiguration"`
		Xmlns                 string   `xml:"xmlns:tptz,attr"`
		PTZConfigurationToken string   `xml:"tptz:PTZConfigurationToken"`
	}

	type GetConfigurationResponse struct {
		XMLName          xml.Name `xml:"GetConfigurationResponse"`
		PTZConfiguration struct {
			Token     string `xml:"token,attr"`
			Name      string `xml:"Name"`
			UseCount  int    `xml:"UseCount"`
			NodeToken string `xml:"NodeToken"`
		} `xml:"PTZConfiguration"`
	}

	req := GetConfiguration{
		Xmlns:                 Namespace,
		PTZConfigurationToken: configurationToken,
	}

	var resp GetConfigurationResponse

	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetConfiguration failed: %w", err)
	}

	return &PTZConfiguration{
		Token:     resp.PTZConfiguration.Token,
		Name:      resp.PTZConfiguration.Name,
		UseCount:  resp.PTZConfiguration.UseCount,
		NodeToken: resp.PTZConfiguration.NodeToken,
	}, nil
}

// GetConfigurations retrieves all PTZ configurations.
func (s *Service) GetConfigurations(ctx context.Context) ([]*PTZConfiguration, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetConfigurations struct {
		XMLName xml.Name `xml:"tptz:GetConfigurations"`
		Xmlns   string   `xml:"xmlns:tptz,attr"`
	}

	type GetConfigurationsResponse struct {
		XMLName          xml.Name `xml:"GetConfigurationsResponse"`
		PTZConfiguration []struct {
			Token     string `xml:"token,attr"`
			Name      string `xml:"Name"`
			UseCount  int    `xml:"UseCount"`
			NodeToken string `xml:"NodeToken"`
			PanTilt   *struct {
				Range *struct {
					URI    string            `xml:"URI"`
					XRange *types.FloatRange `xml:"XRange"`
					YRange *types.FloatRange `xml:"YRange"`
				} `xml:"Range"`
			} `xml:"PanTiltLimits"`
			Zoom *struct {
				Range *struct {
					URI    string            `xml:"URI"`
					XRange *types.FloatRange `xml:"XRange"`
				} `xml:"Range"`
			} `xml:"ZoomLimits"`
		} `xml:"PTZConfiguration"`
	}

	req := GetConfigurations{
		Xmlns: Namespace,
	}

	var resp GetConfigurationsResponse

	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetConfigurations failed: %w", err)
	}

	configs := make([]*PTZConfiguration, len(resp.PTZConfiguration))
	for i, cfg := range resp.PTZConfiguration {
		configs[i] = &PTZConfiguration{
			Token:     cfg.Token,
			Name:      cfg.Name,
			UseCount:  cfg.UseCount,
			NodeToken: cfg.NodeToken,
		}

		if cfg.PanTilt != nil && cfg.PanTilt.Range != nil {
			configs[i].PanTiltLimits = &PanTiltLimits{Range: &Space2DDescription{
				URI:    cfg.PanTilt.Range.URI,
				XRange: cfg.PanTilt.Range.XRange,
				YRange: cfg.PanTilt.Range.YRange,
			}}
		}

		if cfg.Zoom != nil && cfg.Zoom.Range != nil {
			configs[i].ZoomLimits = &ZoomLimits{Range: &Space1DDescription{
				URI:    cfg.Zoom.Range.URI,
				XRange: cfg.Zoom.Range.XRange,
			}}
		}
	}

	return configs, nil
}

// GetConfigurationOptions retrieves the valid ranges (spaces, speeds,
// timeouts) of one PTZ configuration — the data a PTZ control UI needs.
func (s *Service) GetConfigurationOptions(ctx context.Context, configurationToken string) (*PTZConfigurationOptions, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetConfigurationOptions struct {
		XMLName               xml.Name `xml:"tptz:GetConfigurationOptions"`
		Xmlns                 string   `xml:"xmlns:tptz,attr"`
		PTZConfigurationToken string   `xml:"tptz:PTZConfigurationToken"`
	}

	type space2DOut struct {
		URI    string            `xml:"URI"`
		XRange *types.FloatRange `xml:"XRange"`
		YRange *types.FloatRange `xml:"YRange"`
	}

	type space1DOut struct {
		URI    string            `xml:"URI"`
		XRange *types.FloatRange `xml:"XRange"`
	}

	type GetConfigurationOptionsResponse struct {
		XMLName xml.Name `xml:"GetConfigurationOptionsResponse"`
		Options struct {
			Spaces struct {
				AbsolutePanTiltPositionSpace    []space2DOut `xml:"AbsolutePanTiltPositionSpace"`
				AbsoluteZoomPositionSpace       []space1DOut `xml:"AbsoluteZoomPositionSpace"`
				RelativePanTiltTranslationSpace []space2DOut `xml:"RelativePanTiltTranslationSpace"`
				RelativeZoomTranslationSpace    []space1DOut `xml:"RelativeZoomTranslationSpace"`
				ContinuousPanTiltVelocitySpace  []space2DOut `xml:"ContinuousPanTiltVelocitySpace"`
				ContinuousZoomVelocitySpace     []space1DOut `xml:"ContinuousZoomVelocitySpace"`
			} `xml:"Spaces"`
			PTZTimeout string `xml:"PTZTimeout"`
		} `xml:"PTZConfigurationOptions"`
	}

	req := GetConfigurationOptions{
		Xmlns:                 Namespace,
		PTZConfigurationToken: configurationToken,
	}

	var resp GetConfigurationOptionsResponse
	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetConfigurationOptions failed: %w", err)
	}

	to2D := func(in []space2DOut) []Space2DDescription {
		out := make([]Space2DDescription, 0, len(in))
		for _, sp := range in {
			out = append(out, Space2DDescription(sp))
		}

		return out
	}
	to1D := func(in []space1DOut) []Space1DDescription {
		out := make([]Space1DDescription, 0, len(in))
		for _, sp := range in {
			out = append(out, Space1DDescription(sp))
		}

		return out
	}

	return &PTZConfigurationOptions{
		Spaces: PTZSpaces{
			AbsolutePanTiltPositionSpace:    to2D(resp.Options.Spaces.AbsolutePanTiltPositionSpace),
			AbsoluteZoomPositionSpace:       to1D(resp.Options.Spaces.AbsoluteZoomPositionSpace),
			RelativePanTiltTranslationSpace: to2D(resp.Options.Spaces.RelativePanTiltTranslationSpace),
			RelativeZoomTranslationSpace:    to1D(resp.Options.Spaces.RelativeZoomTranslationSpace),
			ContinuousPanTiltVelocitySpace:  to2D(resp.Options.Spaces.ContinuousPanTiltVelocitySpace),
			ContinuousZoomVelocitySpace:     to1D(resp.Options.Spaces.ContinuousZoomVelocitySpace),
		},
		PTZTimeout: parseXsDuration(resp.Options.PTZTimeout),
	}, nil
}

// ptzConfigurationOut is the tt:PTZConfiguration serialization shape for
// SetConfiguration — schema-typed children carry the tt: prefix (#90).
type ptzConfigurationOut struct {
	Token         string               `xml:"token,attr"`
	Name          string               `xml:"tt:Name"`
	UseCount      int                  `xml:"tt:UseCount"`
	NodeToken     string               `xml:"tt:NodeToken"`
	DefaultSpeed  *ptzSpeedXML         `xml:"tt:DefaultPTZSpeed,omitempty"`
	PTZTimeout    string               `xml:"tt:DefaultPTZTimeout,omitempty"`
	PanTiltLimits *ptzPanTiltLimitsOut `xml:"tt:PanTiltLimits,omitempty"`
	ZoomLimits    *ptzZoomLimitsOut    `xml:"tt:ZoomLimits,omitempty"`
}

type ptzPanTiltLimitsOut struct {
	Range *ptzSpace2DOut `xml:"tt:Range"`
}

type ptzZoomLimitsOut struct {
	Range *ptzSpace1DOut `xml:"tt:Range"`
}

type ptzSpace2DOut struct {
	URI    string            `xml:"tt:URI"`
	XRange *types.FloatRange `xml:"tt:XRange"`
	YRange *types.FloatRange `xml:"tt:YRange"`
}

type ptzSpace1DOut struct {
	URI    string            `xml:"tt:URI"`
	XRange *types.FloatRange `xml:"tt:XRange"`
}

// SetConfiguration pushes a modified PTZ configuration back to the device.
// forcePersistence asks the device to keep the change across reboots.
func (s *Service) SetConfiguration(ctx context.Context, configuration *PTZConfiguration, forcePersistence bool) error {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return types.ErrServiceNotSupported
	}

	type SetConfiguration struct {
		XMLName          xml.Name            `xml:"tptz:SetConfiguration"`
		Xmlns            string              `xml:"xmlns:tptz,attr"`
		XmlnsTT          string              `xml:"xmlns:tt,attr"`
		Configuration    ptzConfigurationOut `xml:"tptz:PTZConfiguration"`
		ForcePersistence bool                `xml:"tptz:ForcePersistence"`
	}

	out := ptzConfigurationOut{
		Token:     configuration.Token,
		Name:      configuration.Name,
		UseCount:  configuration.UseCount,
		NodeToken: configuration.NodeToken,
	}
	if configuration.DefaultPTZSpeed != nil {
		out.DefaultSpeed = convertToPTZSpeedXML(configuration.DefaultPTZSpeed)
	}
	if configuration.DefaultPTZTimeout > 0 {
		out.PTZTimeout = formatXsDuration(configuration.DefaultPTZTimeout)
	}
	if configuration.PanTiltLimits != nil && configuration.PanTiltLimits.Range != nil {
		out.PanTiltLimits = &ptzPanTiltLimitsOut{Range: &ptzSpace2DOut{
			URI:    configuration.PanTiltLimits.Range.URI,
			XRange: configuration.PanTiltLimits.Range.XRange,
			YRange: configuration.PanTiltLimits.Range.YRange,
		}}
	}
	if configuration.ZoomLimits != nil && configuration.ZoomLimits.Range != nil {
		out.ZoomLimits = &ptzZoomLimitsOut{Range: &ptzSpace1DOut{
			URI:    configuration.ZoomLimits.Range.URI,
			XRange: configuration.ZoomLimits.Range.XRange,
		}}
	}

	req := SetConfiguration{
		Xmlns:            Namespace,
		XmlnsTT:          schemaNamespace,
		Configuration:    out,
		ForcePersistence: forcePersistence,
	}

	if err := s.c.Call(ctx, endpoint, "", req, nil); err != nil {
		return fmt.Errorf("SetConfiguration failed: %w", err)
	}

	return nil
}

// SendAuxiliaryCommand triggers a vendor-specific auxiliary action
// (wipers, heaters, IR lamps, ...) and returns the device's reply data.
func (s *Service) SendAuxiliaryCommand(ctx context.Context, profileToken string, auxData AuxiliaryData) (AuxiliaryData, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return "", types.ErrServiceNotSupported
	}

	type SendAuxiliaryCommand struct {
		XMLName      xml.Name      `xml:"tptz:SendAuxiliaryCommand"`
		Xmlns        string        `xml:"xmlns:tptz,attr"`
		XmlnsTT      string        `xml:"xmlns:tt,attr"`
		ProfileToken string        `xml:"tptz:ProfileToken"`
		Auxiliary    AuxiliaryData `xml:"tt:AuxiliaryData"`
	}

	type AuxiliaryCommandResponse struct {
		XMLName   xml.Name      `xml:"AuxiliaryCommandResponse"`
		Auxiliary AuxiliaryData `xml:"AuxiliaryData"`
	}

	req := SendAuxiliaryCommand{
		Xmlns:        Namespace,
		XmlnsTT:      schemaNamespace,
		ProfileToken: profileToken,
		Auxiliary:    auxData,
	}

	var resp AuxiliaryCommandResponse
	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return "", fmt.Errorf("SendAuxiliaryCommand failed: %w", err)
	}

	return resp.Auxiliary, nil
}

// GetNodes enumerates the PTZ nodes of the device.
func (s *Service) GetNodes(ctx context.Context) ([]*PTZNode, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type space2DOut struct {
		URI    string            `xml:"URI"`
		XRange *types.FloatRange `xml:"XRange"`
		YRange *types.FloatRange `xml:"YRange"`
	}

	type space1DOut struct {
		URI    string            `xml:"URI"`
		XRange *types.FloatRange `xml:"XRange"`
	}

	type nodeOut struct {
		Token             string `xml:"token,attr"`
		Name              string `xml:"Name"`
		FixedHomePosition bool   `xml:"FixedHomePosition,attr"`
		HomeSupported     *bool  `xml:"HomeSupported,attr"`
		MaxPresets        int    `xml:"MaximumNumberOfPresets"`
		Spaces            *struct {
			AbsolutePanTiltPositionSpace    []space2DOut `xml:"AbsolutePanTiltPositionSpace"`
			AbsoluteZoomPositionSpace       []space1DOut `xml:"AbsoluteZoomPositionSpace"`
			RelativePanTiltTranslationSpace []space2DOut `xml:"RelativePanTiltTranslationSpace"`
			RelativeZoomTranslationSpace    []space1DOut `xml:"RelativeZoomTranslationSpace"`
			ContinuousPanTiltVelocitySpace  []space2DOut `xml:"ContinuousPanTiltVelocitySpace"`
			ContinuousZoomVelocitySpace     []space1DOut `xml:"ContinuousZoomVelocitySpace"`
		} `xml:"SupportedPTZSpaces"`
		Extension *struct {
			SupportedPresetTour *struct {
				MaxTours   int                   `xml:"MaximumNumberOfPresetTours"`
				Operations []PresetTourOperation `xml:"PTZPresetTourOperation"`
			} `xml:"SupportedPresetTour"`
		} `xml:"Extension"`
	}

	type GetNodesResponse struct {
		XMLName xml.Name  `xml:"GetNodesResponse"`
		Nodes   []nodeOut `xml:"PTZNode"`
	}

	req := struct {
		XMLName xml.Name `xml:"tptz:GetNodes"`
		Xmlns   string   `xml:"xmlns:tptz,attr"`
	}{Xmlns: Namespace}

	var resp GetNodesResponse
	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetNodes failed: %w", err)
	}

	to2D := func(in []space2DOut) []Space2DDescription {
		out := make([]Space2DDescription, 0, len(in))
		for _, sp := range in {
			out = append(out, Space2DDescription(sp))
		}

		return out
	}
	to1D := func(in []space1DOut) []Space1DDescription {
		out := make([]Space1DDescription, 0, len(in))
		for _, sp := range in {
			out = append(out, Space1DDescription(sp))
		}

		return out
	}

	nodes := make([]*PTZNode, 0, len(resp.Nodes))
	for _, n := range resp.Nodes {
		node := &PTZNode{
			Token:                  n.Token,
			Name:                   n.Name,
			FixedHomePosition:      n.FixedHomePosition,
			MaximumNumberOfPresets: n.MaxPresets,
		}
		if n.HomeSupported != nil {
			node.HomeSupported = *n.HomeSupported
		}
		if n.Spaces != nil {
			node.SupportedPTZSpaces = &PTZSpaces{
				AbsolutePanTiltPositionSpace:    to2D(n.Spaces.AbsolutePanTiltPositionSpace),
				AbsoluteZoomPositionSpace:       to1D(n.Spaces.AbsoluteZoomPositionSpace),
				RelativePanTiltTranslationSpace: to2D(n.Spaces.RelativePanTiltTranslationSpace),
				RelativeZoomTranslationSpace:    to1D(n.Spaces.RelativeZoomTranslationSpace),
				ContinuousPanTiltVelocitySpace:  to2D(n.Spaces.ContinuousPanTiltVelocitySpace),
				ContinuousZoomVelocitySpace:     to1D(n.Spaces.ContinuousZoomVelocitySpace),
			}
		}
		if n.Extension != nil && n.Extension.SupportedPresetTour != nil {
			sup := n.Extension.SupportedPresetTour
			node.SupportedPresetTour = &PTZPresetTourSupported{
				MaximumNumberOfPresetTours: sup.MaxTours,
				Operations:                 sup.Operations,
			}
		}
		nodes = append(nodes, node)
	}

	return nodes, nil
}

// GetServiceCapabilities reports the device's optional PTZ operations.
func (s *Service) GetServiceCapabilities(ctx context.Context) (*PTZServiceCapabilities, error) {
	endpoint := s.c.EndpointFor(api.ServicePTZ)
	if endpoint == "" {
		return nil, types.ErrServiceNotSupported
	}

	type GetServiceCapabilities struct {
		XMLName xml.Name `xml:"tptz:GetServiceCapabilities"`
		Xmlns   string   `xml:"xmlns:tptz,attr"`
	}

	type GetServiceCapabilitiesResponse struct {
		XMLName xml.Name `xml:"GetServiceCapabilitiesResponse"`
		Caps    struct {
			EFlip                       bool `xml:"EFlip,attr"`
			Reverse                     bool `xml:"Reverse,attr"`
			GetCompatibleConfigurations bool `xml:"GetCompatibleConfigurations,attr"`
		} `xml:"Capabilities"`
	}

	req := GetServiceCapabilities{Xmlns: Namespace}

	var resp GetServiceCapabilitiesResponse
	if err := s.c.Call(ctx, endpoint, "", req, &resp); err != nil {
		return nil, fmt.Errorf("GetServiceCapabilities failed: %w", err)
	}

	return &PTZServiceCapabilities{
		EFlip:                       resp.Caps.EFlip,
		Reverse:                     resp.Caps.Reverse,
		GetCompatibleConfigurations: resp.Caps.GetCompatibleConfigurations,
	}, nil
}

// parseXsDuration parses the subset of xs:duration PTZ fields actually
// carry: PT[hH][mM][s[.f]S] (and days PTnD). Anything unparseable yields 0.
func parseXsDuration(s string) time.Duration {
	if s == "" {
		return 0
	}

	neg := false
	rest := s
	if rest[0] == '-' || rest[0] == '+' {
		neg = rest[0] == '-'
		rest = rest[1:]
	}
	var d time.Duration
	// Forms without PT prefix (rare, per-spec invalid) parse as plain time.
	if len(rest) >= 2 && rest[0] == 'P' {
		if rest[1] == 'T' {
			rest = rest[2:]
		} else {
			// PnD: days only.
			if end := strings.IndexByte(rest, 'D'); end > 1 {
				if days, err := strconv.Atoi(rest[1:end]); err == nil {
					d = time.Duration(days) * 24 * time.Hour
				}
			}

			return durSigned(d, neg)
		}
	}

	var num []byte
	flush := func(unit time.Duration) {
		if len(num) == 0 {
			return
		}
		if v, err := strconv.ParseFloat(string(num), 64); err == nil {
			d += time.Duration(v * float64(unit))
		}
		num = num[:0]
	}
	for i := range len(rest) {
		switch c := rest[i]; {
		case (c >= '0' && c <= '9') || c == '.':
			num = append(num, c)
		case c == 'H':
			flush(time.Hour)
		case c == 'M':
			flush(time.Minute)
		case c == 'S':
			flush(time.Second)
		case c == 'D':
			flush(24 * time.Hour)
		}
	}

	return durSigned(d, neg)
}

func durSigned(d time.Duration, neg bool) time.Duration {
	if neg {
		return -d
	}

	return d
}

// formatXsDuration renders a duration as xs:duration (PT5S style) — the
// inverse of parseXsDuration for the round-trip SetConfiguration path.
func formatXsDuration(d time.Duration) string {
	if d <= 0 {
		return "PT0S"
	}

	secs := int64(d.Seconds())
	h := secs / 3600
	m := (secs % 3600) / 60
	s := secs % 60

	var b strings.Builder
	b.WriteString("PT")
	if h > 0 {
		b.WriteString(strconv.FormatInt(h, 10))
		b.WriteByte('H')
	}
	if m > 0 {
		b.WriteString(strconv.FormatInt(m, 10))
		b.WriteByte('M')
	}
	if s > 0 || b.Len() == 2 {
		b.WriteString(strconv.FormatInt(s, 10))
		b.WriteByte('S')
	}

	return b.String()
}

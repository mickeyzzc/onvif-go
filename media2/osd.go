// Media2 OSD family (tr2:GetOSDs, SetOSD, CreateOSD, DeleteOSD,
// GetOSDOptions). The OSD entity itself is the ver10/schema
// tt:OSDConfiguration type carried inside tr2-local request/response
// wrappers.
package media2

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"strings"

	"github.com/mickeyzzc/onvif-go/v2/internal/api"
)

// ErrOSDNotFound is returned by GetOSD when the device's GetOSDs answer
// contains no OSD for the requested token.
var ErrOSDNotFound = errors.New("media2: OSD not found")

// OSDConfiguration is tt:OSDConfiguration: one on-screen display item bound
// to a video source configuration.
type OSDConfiguration struct {
	Token                         string                 `xml:"token,attr"`
	VideoSourceConfigurationToken string                 `xml:"VideoSourceConfigurationToken"`
	Type                          string                 `xml:"Type"`
	Position                      *OSDPosition           `xml:"Position"`
	TextString                    *OSDTextConfiguration  `xml:"TextString"`
	Image                         *OSDImageConfiguration `xml:"Image"`
}

// OSDPosition is tt:OSDPosConfiguration: a position type (UpperLeft/
// UpperRight/LowerLeft/LowerRight/Custom) and optional custom coordinate.
type OSDPosition struct {
	Type string `xml:"Type"`
	Pos  *Point `xml:"Pos"`
}

// Point is tt:Vector (x/y attributes).
type Point struct {
	X float32 `xml:"x,attr"`
	Y float32 `xml:"y,attr"`
}

// OSDTextConfiguration is tt:OSDTextConfiguration.
type OSDTextConfiguration struct {
	Type             string    `xml:"Type"`
	DateFormat       string    `xml:"DateFormat"`
	TimeFormat       string    `xml:"TimeFormat"`
	FontSize         int       `xml:"FontSize"`
	FontColor        *OSDColor `xml:"FontColor"`
	BackgroundColor  *OSDColor `xml:"BackgroundColor"`
	PlainText        string    `xml:"PlainText"`
	IsPersistentText *bool     `xml:"IsPersistentText,attr"`
}

// OSDColor is tt:OSDColor.
type OSDColor struct {
	Transparent *int   `xml:"Transparent,attr"`
	Color       *Color `xml:"Color"`
}

// Color is tt:Color.
type Color struct {
	X          float32  `xml:"X,attr"`
	Y          float32  `xml:"Y,attr"`
	Z          float32  `xml:"Z,attr"`
	Colorspace string   `xml:"Colorspace,attr"`
	Likelihood *float32 `xml:"Likelihood,attr"`
}

// OSDImageConfiguration is tt:OSDImgConfiguration.
type OSDImageConfiguration struct {
	ImgPath string `xml:"ImgPath"`
}

// MaximumNumberOfOSDs is tt:MaximumNumberOfOSDs.
type MaximumNumberOfOSDs struct {
	Total       int `xml:"Total,attr"`
	Image       int `xml:"Image,attr"`
	PlainText   int `xml:"PlainText,attr"`
	Date        int `xml:"Date,attr"`
	Time        int `xml:"Time,attr"`
	DateAndTime int `xml:"DateAndTime,attr"`
}

// OSDConfigurationOptions is tt:OSDConfigurationOptions.
type OSDConfigurationOptions struct {
	MaximumNumberOfOSDs MaximumNumberOfOSDs `xml:"MaximumNumberOfOSDs"`
	Types               []string            `xml:"Type"`
	PositionOptions     []string            `xml:"PositionOption"`
	TextOption          *OSDTextOptions     `xml:"TextOption"`
	ImageOption         *OSDImageOptions    `xml:"ImageOption"`
}

// OSDTextOptions is tt:OSDTextOptions.
type OSDTextOptions struct {
	Types           []string         `xml:"Type"`
	FontSizeRange   *IntRange        `xml:"FontSizeRange"`
	DateFormats     []string         `xml:"DateFormat"`
	TimeFormats     []string         `xml:"TimeFormat"`
	FontColor       *OSDColorOptions `xml:"FontColor"`
	BackgroundColor *OSDColorOptions `xml:"BackgroundColor"`
}

// OSDColorOptions is tt:OSDColorOptions.
type OSDColorOptions struct {
	Color       *ColorOptions `xml:"Color"`
	Transparent *IntRange     `xml:"Transparent"`
}

// ColorOptions is tt:ColorOptions.
type ColorOptions struct {
	Colors           []Color           `xml:"ColorList"`
	ColorspaceRanges []ColorspaceRange `xml:"ColorspaceRange"`
}

// ColorspaceRange is tt:ColorspaceRange.
type ColorspaceRange struct {
	X          FloatRange `xml:"X"`
	Y          FloatRange `xml:"Y"`
	Z          FloatRange `xml:"Z"`
	Colorspace string     `xml:"Colorspace"`
}

// OSDImageOptions is tt:OSDImgOptions.
type OSDImageOptions struct {
	ImagePaths       []string
	FormatsSupported []string
	MaxSize          int
	MaxWidth         int
	MaxHeight        int
}

// UnmarshalXML decodes tt:OSDImgOptions: ImagePath children plus the
// space-separated FormatsSupported attribute and the size attributes.
func (o *OSDImageOptions) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var wire struct {
		FormatsSupported string   `xml:"FormatsSupported,attr"`
		MaxSize          int      `xml:"MaxSize,attr"`
		MaxWidth         int      `xml:"MaxWidth,attr"`
		MaxHeight        int      `xml:"MaxHeight,attr"`
		ImagePaths       []string `xml:"ImagePath"`
	}
	if err := d.DecodeElement(&wire, &start); err != nil {
		return err
	}

	o.ImagePaths = wire.ImagePaths
	o.FormatsSupported = strings.Fields(wire.FormatsSupported)
	o.MaxSize = wire.MaxSize
	o.MaxWidth = wire.MaxWidth
	o.MaxHeight = wire.MaxHeight

	return nil
}

// Request wire shapes: tr2-local wrappers with tt:OSDConfiguration /
// tt:OSDConfigurationOptions payload children.

type getOSDsReq struct {
	XMLName            xml.Name `xml:"tr2:GetOSDs"`
	Xmlns              string   `xml:"xmlns:tr2,attr"`
	OSDToken           string   `xml:"tr2:OSDToken,omitempty"`
	ConfigurationToken string   `xml:"tr2:ConfigurationToken,omitempty"`
}

type setOSDReq struct {
	XMLName xml.Name            `xml:"tr2:SetOSD"`
	Xmlns   string              `xml:"xmlns:tr2,attr"`
	XmlnsTT string              `xml:"xmlns:tt,attr"`
	OSD     osdConfigurationOut `xml:"tr2:OSD"`
}

type createOSDReq struct {
	XMLName xml.Name            `xml:"tr2:CreateOSD"`
	Xmlns   string              `xml:"xmlns:tr2,attr"`
	XmlnsTT string              `xml:"xmlns:tt,attr"`
	OSD     osdConfigurationOut `xml:"tr2:OSD"`
}

type deleteOSDReq struct {
	XMLName  xml.Name `xml:"tr2:DeleteOSD"`
	Xmlns    string   `xml:"xmlns:tr2,attr"`
	OSDToken string   `xml:"tr2:OSDToken"`
}

type getOSDOptionsReq struct {
	XMLName            xml.Name `xml:"tr2:GetOSDOptions"`
	Xmlns              string   `xml:"xmlns:tr2,attr"`
	ConfigurationToken string   `xml:"tr2:ConfigurationToken"`
}

// osdConfigurationOut is the tt:OSDConfiguration serialization shape; its
// children resolve to the ver10/schema namespace (tt).
type osdConfigurationOut struct {
	Token                         string          `xml:"token,attr,omitempty"`
	VideoSourceConfigurationToken string          `xml:"tt:VideoSourceConfigurationToken"`
	Type                          string          `xml:"tt:Type"`
	Position                      *osdPositionOut `xml:"tt:Position,omitempty"`
	TextString                    *osdTextOut     `xml:"tt:TextString,omitempty"`
	Image                         *osdImageOut    `xml:"tt:Image,omitempty"`
}

type osdPositionOut struct {
	Type string    `xml:"tt:Type"`
	Pos  *pointOut `xml:"tt:Pos,omitempty"`
}

type pointOut struct {
	X float32 `xml:"x,attr"`
	Y float32 `xml:"y,attr"`
}

type osdTextOut struct {
	Type             string       `xml:"tt:Type"`
	DateFormat       string       `xml:"tt:DateFormat,omitempty"`
	TimeFormat       string       `xml:"tt:TimeFormat,omitempty"`
	FontSize         int          `xml:"tt:FontSize,omitempty"`
	FontColor        *osdColorOut `xml:"tt:FontColor,omitempty"`
	BackgroundColor  *osdColorOut `xml:"tt:BackgroundColor,omitempty"`
	PlainText        string       `xml:"tt:PlainText,omitempty"`
	IsPersistentText *bool        `xml:"IsPersistentText,attr,omitempty"`
}

type osdColorOut struct {
	Transparent *int      `xml:"Transparent,attr,omitempty"`
	Color       *colorOut `xml:"tt:Color,omitempty"`
}

type colorOut struct {
	X          float32  `xml:"X,attr"`
	Y          float32  `xml:"Y,attr"`
	Z          float32  `xml:"Z,attr"`
	Colorspace string   `xml:"Colorspace,attr,omitempty"`
	Likelihood *float32 `xml:"Likelihood,attr,omitempty"`
}

type osdImageOut struct {
	ImgPath string `xml:"tt:ImgPath"`
}

func toOSDConfigurationOut(in *OSDConfiguration) osdConfigurationOut {
	out := osdConfigurationOut{
		Token:                         in.Token,
		VideoSourceConfigurationToken: in.VideoSourceConfigurationToken,
		Type:                          in.Type,
	}
	if in.Position != nil {
		out.Position = &osdPositionOut{Type: in.Position.Type}
		if in.Position.Pos != nil {
			out.Position.Pos = &pointOut{X: in.Position.Pos.X, Y: in.Position.Pos.Y}
		}
	}
	if in.TextString != nil {
		out.TextString = toOSDTextOut(in.TextString)
	}
	if in.Image != nil {
		out.Image = &osdImageOut{ImgPath: in.Image.ImgPath}
	}

	return out
}

func toOSDTextOut(in *OSDTextConfiguration) *osdTextOut {
	out := &osdTextOut{
		Type:             in.Type,
		DateFormat:       in.DateFormat,
		TimeFormat:       in.TimeFormat,
		FontSize:         in.FontSize,
		FontColor:        toOSDColorOut(in.FontColor),
		BackgroundColor:  toOSDColorOut(in.BackgroundColor),
		PlainText:        in.PlainText,
		IsPersistentText: in.IsPersistentText,
	}

	return out
}

func toOSDColorOut(in *OSDColor) *osdColorOut {
	if in == nil {
		return nil
	}

	out := &osdColorOut{Transparent: in.Transparent}
	if in.Color != nil {
		out.Color = &colorOut{
			X:          in.Color.X,
			Y:          in.Color.Y,
			Z:          in.Color.Z,
			Colorspace: in.Color.Colorspace,
			Likelihood: in.Color.Likelihood,
		}
	}

	return out
}

// GetOSDs lists the OSD configurations; a non-empty configurationToken
// filters to the OSDs associated with that video source configuration.
func (s *Service) GetOSDs(ctx context.Context, configurationToken string) ([]*OSDConfiguration, error) {
	type response struct {
		XMLName xml.Name           `xml:"GetOSDsResponse"`
		OSDs    []OSDConfiguration `xml:"OSDs"`
	}

	req := &getOSDsReq{Xmlns: Namespace, ConfigurationToken: configurationToken}

	var resp response
	if err := s.c.Call(ctx, s.c.EndpointFor(api.ServiceMedia2), "", req, &resp); err != nil {
		return nil, fmt.Errorf("media2 GetOSDs failed: %w", err)
	}

	osds := make([]*OSDConfiguration, 0, len(resp.OSDs))
	for i := range resp.OSDs {
		osds = append(osds, &resp.OSDs[i])
	}

	return osds, nil
}

// GetOSD fetches one OSD by token. The ver20/media WSDL has no standalone
// GetOSD operation: the token is passed through the GetOSDs OSDToken
// filter and the first match is returned; ErrOSDNotFound is returned when
// the device answers no matching OSD.
func (s *Service) GetOSD(ctx context.Context, osdToken string) (*OSDConfiguration, error) {
	type response struct {
		XMLName xml.Name           `xml:"GetOSDsResponse"`
		OSDs    []OSDConfiguration `xml:"OSDs"`
	}

	req := &getOSDsReq{Xmlns: Namespace, OSDToken: osdToken}

	var resp response
	if err := s.c.Call(ctx, s.c.EndpointFor(api.ServiceMedia2), "", req, &resp); err != nil {
		return nil, fmt.Errorf("media2 GetOSD failed: %w", err)
	}

	if len(resp.OSDs) == 0 {
		return nil, fmt.Errorf("media2 GetOSD %q: %w", osdToken, ErrOSDNotFound)
	}

	return &resp.OSDs[0], nil
}

// SetOSD updates an existing OSD configuration.
func (s *Service) SetOSD(ctx context.Context, osd *OSDConfiguration) error {
	if osd == nil {
		return fmt.Errorf("media2 SetOSD failed: nil OSD configuration")
	}

	req := &setOSDReq{
		Xmlns:   Namespace,
		XmlnsTT: SchemaNamespace,
		OSD:     toOSDConfigurationOut(osd),
	}
	if err := s.c.Call(ctx, s.c.EndpointFor(api.ServiceMedia2), "", req, nil); err != nil {
		return fmt.Errorf("media2 SetOSD failed: %w", err)
	}

	return nil
}

// CreateOSD creates an OSD configuration; the device assigns the token and
// returns it in OSDToken.
func (s *Service) CreateOSD(ctx context.Context, osd *OSDConfiguration) (*OSDConfiguration, error) {
	if osd == nil {
		return nil, fmt.Errorf("media2 CreateOSD failed: nil OSD configuration")
	}

	type response struct {
		XMLName  xml.Name `xml:"CreateOSDResponse"`
		OSDToken string   `xml:"OSDToken"`
	}

	req := &createOSDReq{
		Xmlns:   Namespace,
		XmlnsTT: SchemaNamespace,
		OSD:     toOSDConfigurationOut(osd),
	}

	var resp response
	if err := s.c.Call(ctx, s.c.EndpointFor(api.ServiceMedia2), "", req, &resp); err != nil {
		return nil, fmt.Errorf("media2 CreateOSD failed: %w", err)
	}

	return &OSDConfiguration{Token: resp.OSDToken}, nil
}

// DeleteOSD removes an OSD configuration by token.
func (s *Service) DeleteOSD(ctx context.Context, osdToken string) error {
	req := &deleteOSDReq{Xmlns: Namespace, OSDToken: osdToken}
	if err := s.c.Call(ctx, s.c.EndpointFor(api.ServiceMedia2), "", req, nil); err != nil {
		return fmt.Errorf("media2 DeleteOSD failed: %w", err)
	}

	return nil
}

// GetOSDOptions returns the OSD capabilities/options for a video source
// configuration token.
func (s *Service) GetOSDOptions(ctx context.Context, configurationToken string) (*OSDConfigurationOptions, error) {
	type response struct {
		XMLName    xml.Name                `xml:"GetOSDOptionsResponse"`
		OSDOptions OSDConfigurationOptions `xml:"OSDOptions"`
	}

	req := &getOSDOptionsReq{Xmlns: Namespace, ConfigurationToken: configurationToken}

	var resp response
	if err := s.c.Call(ctx, s.c.EndpointFor(api.ServiceMedia2), "", req, &resp); err != nil {
		return nil, fmt.Errorf("media2 GetOSDOptions failed: %w", err)
	}

	return &resp.OSDOptions, nil
}

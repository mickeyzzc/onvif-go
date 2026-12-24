// Media2 profile creation/deletion (tr2:CreateProfile, tr2:DeleteProfile).
package media2

import (
	"context"
	"encoding/xml"
	"fmt"

	"github.com/mickeyzzc/onvif-go/v2/internal/api"
)

// configurationRefOut is the tr2:ConfigurationRef request element
// (locally declared in the ver20/media WSDL → tr2 namespace).
type configurationRefOut struct {
	Type  string `xml:"tr2:Type"`
	Token string `xml:"tr2:Token,omitempty"`
}

type createProfileReq struct {
	XMLName       xml.Name              `xml:"tr2:CreateProfile"`
	Xmlns         string                `xml:"xmlns:tr2,attr"`
	Name          string                `xml:"tr2:Name"`
	Configuration []configurationRefOut `xml:"tr2:Configuration,omitempty"`
}

type deleteProfileReq struct {
	XMLName xml.Name `xml:"tr2:DeleteProfile"`
	Xmlns   string   `xml:"xmlns:tr2,attr"`
	Token   string   `xml:"tr2:Token"`
}

// CreateProfile creates a profile with an optional set of existing
// configurations attached (Type is the tr2:ConfigurationEnumeration value,
// Token the configuration token). The tr2 response carries only the new
// token; the returned Profile also records the requested Name. Fixed is
// false because the device-assigned profile can be deleted.
func (s *Service) CreateProfile(
	ctx context.Context,
	name string,
	configurations []ConfigurationRef,
) (*Profile, error) {
	type response struct {
		XMLName xml.Name `xml:"CreateProfileResponse"`
		Token   string   `xml:"Token"`
	}

	req := &createProfileReq{Xmlns: Namespace, Name: name}
	for _, c := range configurations {
		req.Configuration = append(req.Configuration, configurationRefOut{
			Type:  c.Type,
			Token: c.Token,
		})
	}

	var resp response
	if err := s.c.Call(ctx, s.c.EndpointFor(api.ServiceMedia2), "", req, &resp); err != nil {
		return nil, fmt.Errorf("media2 CreateProfile failed: %w", err)
	}

	return &Profile{Token: resp.Token, Name: name}, nil
}

// DeleteProfile deletes a Media2 profile by token (the request element is
// tr2:Token, not tr2:ProfileToken).
func (s *Service) DeleteProfile(ctx context.Context, profileToken string) error {
	req := &deleteProfileReq{Xmlns: Namespace, Token: profileToken}
	if err := s.c.Call(ctx, s.c.EndpointFor(api.ServiceMedia2), "", req, nil); err != nil {
		return fmt.Errorf("media2 DeleteProfile failed: %w", err)
	}

	return nil
}

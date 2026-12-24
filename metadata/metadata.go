// Package metadata parses ONVIF metadata streams — tt:MetadataStream
// documents (metadatastream.xsd, target namespace ver10/schema), the
// Profile M analytics output channel delivered inside the media stream.
// Decoding is lenient by design (unprefixed tags match any namespace), so
// both default-xmlns and prefixed documents from real devices parse.
package metadata

import (
	"encoding/xml"
	"fmt"
	"strings"
	"time"

	"github.com/mickeyzzc/onvif-go/v2/types"
)

// Parse decodes one tt:MetadataStream document: VideoAnalytics frames,
// PTZ status samples, Event notifications, and SensorData samples.
func Parse(data []byte) (*Stream, error) {
	var stream Stream
	if err := xml.Unmarshal(data, &stream); err != nil {
		return nil, fmt.Errorf("parse metadata stream: %w", err)
	}

	return &stream, nil
}

// Stream is the decoded MetadataStream: the analytics frames, PTZ status
// samples, event notifications, and sensor samples it carried.
type Stream struct {
	XMLName    xml.Name     `xml:"http://www.onvif.org/ver10/schema MetadataStream"`
	Frames     []Frame      `xml:"VideoAnalytics>Frame"`
	PTZ        []PTZStatus  `xml:"PTZ>PTZStatus"`
	Events     []Event      `xml:"Event>NotificationMessage"`
	SensorData []SensorData `xml:"SensorData"`
}

// Frame is one tt:Frame: a timestamped scene description.
type Frame struct {
	UtcTime        time.Time       `xml:"UtcTime,attr"`
	Transformation *Transformation `xml:"Transformation"`
	Objects        []Object        `xml:"Object"`
}

// Object is one tracked object (tt:Object extends tt:ObjectId).
type Object struct {
	ObjectID   int64       `xml:"ObjectId,attr"`
	UUID       string      `xml:"UUID,attr"`
	Parent     *int64      `xml:"Parent,attr"`
	Appearance *Appearance `xml:"Appearance"`
	Behaviour  *Behaviour  `xml:"Behaviour"`
}

// Appearance is the tt:Appearance descriptor set.
type Appearance struct {
	Transformation *Transformation `xml:"Transformation"`
	Shape          *Shape          `xml:"Shape"`
	Class          *Class          `xml:"Class"`
	GeoLocation    *GeoLocation    `xml:"GeoLocation"`
}

// Shape is tt:ShapeDescriptor: the object's geometric representation.
type Shape struct {
	BoundingBox     *Rectangle `xml:"BoundingBox"`
	Polygon         []Point    `xml:"Polygon>Point"`
	CenterOfGravity *Point     `xml:"CenterOfGravity"`
}

// Rectangle is tt:Rectangle (axis-aligned, pixel or normalized units per
// the frame's transformation).
type Rectangle struct {
	Bottom float64 `xml:"bottom,attr"`
	Top    float64 `xml:"top,attr"`
	Right  float64 `xml:"right,attr"`
	Left   float64 `xml:"left,attr"`
}

// Point is tt:Vector.
type Point struct {
	X float32 `xml:"x,attr"`
	Y float32 `xml:"y,attr"`
}

// Transformation is tt:Transformation (translate + scale).
type Transformation struct {
	Translate *Point `xml:"Translate"`
	Scale     *Point `xml:"Scale"`
}

// Class is tt:ClassDescriptor: the recognized object types with
// likelihoods. Types is the current form; Candidates the deprecated one.
type Class struct {
	Types      []ClassType      `xml:"Type"`
	Candidates []ClassCandidate `xml:"ClassCandidate"`
}

// ClassType is one tt:StringLikelihood entry.
type ClassType struct {
	Type       string   `xml:",chardata"`
	Likelihood *float32 `xml:"Likelihood,attr"`
}

// ClassCandidate is the deprecated tt:ClassCandidate form.
type ClassCandidate struct {
	Type       string   `xml:"Type"`
	Likelihood *float32 `xml:"Likelihood"`
}

// GeoLocation is tt:GeoLocation (angles in degrees).
type GeoLocation struct {
	Lon *float64 `xml:"lon,attr"`
	Lat *float64 `xml:"lat,attr"`
}

// Behaviour is tt:Behaviour: the object's lifecycle state. Removed/Idle
// are marker elements (empty by schema), so presence is the signal —
// nil means absent.
type Behaviour struct {
	Removed *struct{} `xml:"Removed"`
	Idle    *struct{} `xml:"Idle"`
}

// PTZStatus is tt:PTZStatus: one PTZ status sample from a tt:PTZ stream.
type PTZStatus struct {
	Position    *PTZVector     `xml:"Position"`
	MoveStatus  *PTZMoveStatus `xml:"MoveStatus"`
	Error       string         `xml:"Error"`
	UtcTime     time.Time      `xml:"UtcTime"`
	FieldOfView *FieldOfView   `xml:"FieldOfView"`
}

// PTZVector is tt:PTZVector.
type PTZVector struct {
	PanTilt *Vector2D `xml:"PanTilt"`
	Zoom    *Vector1D `xml:"Zoom"`
}

// Vector2D is tt:Vector2D (x/y attributes plus optional space URI).
type Vector2D struct {
	X     float32 `xml:"x,attr"`
	Y     float32 `xml:"y,attr"`
	Space string  `xml:"space,attr"`
}

// Vector1D is tt:Vector1D (x attribute plus optional space URI).
type Vector1D struct {
	X     float32 `xml:"x,attr"`
	Space string  `xml:"space,attr"`
}

// PTZMoveStatus is tt:PTZMoveStatus: IDLE/MOVING/UNKNOWN per axis.
type PTZMoveStatus struct {
	PanTilt string `xml:"PanTilt"`
	Zoom    string `xml:"Zoom"`
}

// FieldOfView is tt:FieldOfView (degrees).
type FieldOfView struct {
	HFOV float32 `xml:"hfov,attr"`
	VFOV float32 `xml:"vfov,attr"`
}

// SensorData is tt:SensorData: one sensor sample from a MetadataStream.
type SensorData struct {
	UtcTime  time.Time `xml:"UtcTime,attr"`
	SensorID string    `xml:"SensorID,attr"`
	Type     string    `xml:"Type"`
	Value    float32   `xml:"Value"`
}

// Event is one wsnt:NotificationMessage from a tt:EventStream: topic
// (expression + dialect), producer/subscription references, and the ONVIF
// message payload.
type Event struct {
	Topic                 string
	TopicDialect          string
	SubscriptionReference string
	ProducerReference     string
	Message               *EventMessage
}

// EventMessage is one tt:Message event payload (Source/Key/Data simple
// item groups).
type EventMessage struct {
	UtcTime           time.Time
	PropertyOperation string
	Source            []types.SimpleItem
	Key               []types.SimpleItem
	Data              []types.SimpleItem
}

type eventEndpointReferenceIn struct {
	Address string `xml:"Address"`
}

type eventItemIn struct {
	Name  string `xml:"Name,attr"`
	Value string `xml:"Value,attr"`
}

type eventItemGroupIn struct {
	SimpleItems []eventItemIn `xml:"SimpleItem"`
}

func (g eventItemGroupIn) items() []types.SimpleItem {
	if len(g.SimpleItems) == 0 {
		return nil
	}

	items := make([]types.SimpleItem, len(g.SimpleItems))
	for i, item := range g.SimpleItems {
		items[i] = types.SimpleItem{Name: item.Name, Value: item.Value}
	}

	return items
}

type eventMessageIn struct {
	UtcTime           string           `xml:"UtcTime,attr"`
	PropertyOperation string           `xml:"PropertyOperation,attr"`
	Source            eventItemGroupIn `xml:"Source"`
	Key               eventItemGroupIn `xml:"Key"`
	Data              eventItemGroupIn `xml:"Data"`
}

func (m eventMessageIn) isEmpty() bool {
	return m.UtcTime == "" && m.PropertyOperation == "" &&
		len(m.Source.SimpleItems) == 0 && len(m.Key.SimpleItems) == 0 && len(m.Data.SimpleItems) == 0
}

type eventNotificationIn struct {
	Topic struct {
		Dialect string `xml:"Dialect,attr"`
		Value   string `xml:",chardata"`
	} `xml:"Topic"`
	SubscriptionReference eventEndpointReferenceIn `xml:"SubscriptionReference"`
	ProducerReference     eventEndpointReferenceIn `xml:"ProducerReference"`
	Message               struct {
		// Lenient single-layer devices put the tt:Message fields directly
		// on wsnt:Message; the canonical form nests tt:Message inside.
		eventMessageIn
		Inner eventMessageIn `xml:"Message"`
	} `xml:"Message"`
}

// UnmarshalXML decodes one wsnt:NotificationMessage from an EventStream.
// The canonical double-layer form (wsnt:Message wrapping tt:Message) wins
// when present; single-layer payloads fall back to the outer element.
func (e *Event) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var wire eventNotificationIn
	if err := d.DecodeElement(&wire, &start); err != nil {
		return err
	}

	e.Topic = strings.TrimSpace(wire.Topic.Value)
	e.TopicDialect = wire.Topic.Dialect
	e.SubscriptionReference = wire.SubscriptionReference.Address
	e.ProducerReference = wire.ProducerReference.Address

	payload := wire.Message.Inner
	if payload.isEmpty() {
		payload = wire.Message.eventMessageIn
	}
	if payload.isEmpty() {
		return nil
	}

	msg := &EventMessage{
		PropertyOperation: payload.PropertyOperation,
		Source:            payload.Source.items(),
		Key:               payload.Key.items(),
		Data:              payload.Data.items(),
	}
	if payload.UtcTime != "" {
		if t, err := time.Parse(time.RFC3339, payload.UtcTime); err == nil {
			msg.UtcTime = t
		}
	}
	e.Message = msg

	return nil
}

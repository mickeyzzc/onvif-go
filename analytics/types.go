// Package analytics covers the ONVIF ver20 analytics service (tan): the
// rule and analytics-module configuration model behind Profile M. Wire
// contracts follow the official WSDL set — tan-locally-declared elements
// carry the service namespace, tt:Config-typed children the schema
// namespace.
package analytics

import "github.com/mickeyzzc/onvif-go/v2/internal/api"

// Namespace is the ver20 analytics service WSDL namespace (tan).
const Namespace = "http://www.onvif.org/ver20/analytics/wsdl"

// SchemaNamespace is the ver10 schema namespace (tt) — the namespace of
// Config/ItemList-typed payload children.
const SchemaNamespace = "http://www.onvif.org/ver10/schema"

// Service is the analytics service client.
type Service struct {
	c api.Caller
}

// New creates an analytics service bound to a caller.
func New(c api.Caller) *Service { return &Service{c: c} }

// SimpleItem is one tt:ItemList SimpleItem (name/value attribute pair).
type SimpleItem struct {
	Name  string `xml:"Name,attr"`
	Value string `xml:"Value,attr"`
}

// Config is one tt:Config — an analytics module or rule instance: a name,
// its type QName, and the parameter values.
type Config struct {
	Name       string
	Type       string
	Parameters []SimpleItem
}

// ItemDescription describes one simple or complex item of an item list
// (tt:ItemListDescription entries).
type ItemDescription struct {
	Name string `xml:"Name,attr"`
	Type string `xml:"Type,attr"`
}

// ItemListDescription is tt:ItemListDescription: a linear list of simple
// and complex item descriptions. SimpleItems corresponds to
// tt:ItemListDescription/SimpleItemDescription; ElementItems corresponds
// to tt:ItemListDescription/ElementItemDescription.
type ItemListDescription struct {
	SimpleItems  []ItemDescription
	ElementItems []ItemDescription
}

// MessageDescription is one tt:MessageDescription (the ConfigDescription
// Messages entry extends it with tt:ParentTopic). Source/Key/Data describe
// the message item groups; IsProperty marks state/property events.
type MessageDescription struct {
	ParentTopic string
	IsProperty  bool
	Source      *ItemListDescription
	Key         *ItemListDescription
	Data        *ItemListDescription
	Extension   *MessageDescriptionExtension
}

// MessageDescriptionExtension is tt:MessageDescriptionExtension. The
// schema allows vendor/ONVIF extension elements; their XML is preserved
// verbatim in InnerXML.
type MessageDescriptionExtension struct {
	InnerXML string
}

// ConfigDescription is one tt:ConfigDescription — the description of a
// supported module or rule type: its name, the parameters it accepts, and
// the event messages it emits.
type ConfigDescription struct {
	Name         string
	Fixed        bool
	MaxInstances int
	Parameters   []ItemDescription
	Messages     []MessageDescription
}

// Capabilities is the analytics service capability answer.
type Capabilities struct {
	RuleSupport            bool
	AnalyticsModuleSupport bool
}

// Supported is the GetSupported{Rules,AnalyticsModules} answer: schema
// locations plus one description per supported type.
type Supported struct {
	ContentSchemaLocations []string
	Descriptions           []ConfigDescription
}

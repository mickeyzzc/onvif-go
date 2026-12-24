package analytics_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/mickeyzzc/onvif-go/v2/analytics"
	"github.com/mickeyzzc/onvif-go/v2/internal/testutil"
)

// Profile M ConfigDescription message descriptions: tt:ConfigDescription
// carries Messages entries extending tt:MessageDescription with ParentTopic,
// and ItemListDescription children use the official
// SimpleItemDescription/ElementItemDescription pair.
func TestGetSupportedAnalyticsModulesParsesMessageDescriptions(t *testing.T) {
	const resp = `<GetSupportedAnalyticsModulesResponse xmlns:tt="http://www.onvif.org/ver10/schema">
		<SupportedAnalyticsModules>
			<AnalyticsModuleContentSchemaLocation>http://example/detector.xsd</AnalyticsModuleContentSchemaLocation>
			<AnalyticsModuleDescription Name="tt:ObjectDetector" fixed="true" maxInstances="4">
				<Parameters>
					<SimpleItemDescription Name="Sensitivity" Type="xs:float"/>
					<ElementItemDescription Name="Zone" Type="tt:Polygon"/>
				</Parameters>
				<Messages IsProperty="false">
					<Source>
						<SimpleItemDescription Name="VideoSourceConfigurationToken" Type="tt:ReferenceToken"/>
						<SimpleItemDescription Name="VideoAnalyticsConfigurationToken" Type="tt:ReferenceToken"/>
					</Source>
					<Key>
						<SimpleItemDescription Name="ObjectId" Type="tt:ObjectId"/>
					</Key>
					<Data>
						<SimpleItemDescription Name="Class" Type="xs:string"/>
						<ElementItemDescription Name="Shape" Type="tt:ShapeDescriptor"/>
					</Data>
					<Extension><VendorMeta xmlns="urn:vendor">ok</VendorMeta></Extension>
					<ParentTopic>tns1:RuleEngine/ObjectDetector</ParentTopic>
				</Messages>
				<Messages IsProperty="true">
					<Data><SimpleItemDescription Name="State" Type="xs:boolean"/></Data>
					<ParentTopic>tns1:RuleEngine/ObjectDetector/State</ParentTopic>
				</Messages>
			</AnalyticsModuleDescription>
		</SupportedAnalyticsModules>
	</GetSupportedAnalyticsModulesResponse>`

	caller := testutil.NewFakeCaller("http://fake/analytics", func(action, _ string) (string, error) {
		if action != "tan:GetSupportedAnalyticsModules" {
			return "", errors.New("unexpected action " + action)
		}

		return resp, nil
	})

	supported, err := analytics.New(caller).GetSupportedAnalyticsModules(context.Background(), "vac-1")
	if err != nil {
		t.Fatal(err)
	}

	if len(supported.Descriptions) != 1 {
		t.Fatalf("descriptions = %d, want 1", len(supported.Descriptions))
	}
	desc := supported.Descriptions[0]
	if desc.Name != "tt:ObjectDetector" || !desc.Fixed || desc.MaxInstances != 4 {
		t.Errorf("description attributes = %+v", desc)
	}
	if len(desc.Parameters) != 2 || desc.Parameters[0].Name != "Sensitivity" ||
		desc.Parameters[1].Name != "Zone" || desc.Parameters[1].Type != "tt:Polygon" {
		t.Errorf("parameters = %+v", desc.Parameters)
	}

	if len(desc.Messages) != 2 {
		t.Fatalf("messages = %d, want 2", len(desc.Messages))
	}

	event := desc.Messages[0]
	if event.ParentTopic != "tns1:RuleEngine/ObjectDetector" || event.IsProperty {
		t.Errorf("event header = %+v", event)
	}
	if event.Source == nil || len(event.Source.SimpleItems) != 2 ||
		event.Source.SimpleItems[1].Name != "VideoAnalyticsConfigurationToken" {
		t.Errorf("source = %+v", event.Source)
	}
	if event.Key == nil || len(event.Key.SimpleItems) != 1 || event.Key.SimpleItems[0].Name != "ObjectId" {
		t.Errorf("key = %+v", event.Key)
	}
	if event.Data == nil || len(event.Data.SimpleItems) != 1 || event.Data.SimpleItems[0].Name != "Class" ||
		len(event.Data.ElementItems) != 1 || event.Data.ElementItems[0].Name != "Shape" ||
		event.Data.ElementItems[0].Type != "tt:ShapeDescriptor" {
		t.Errorf("data = %+v", event.Data)
	}
	if event.Extension == nil || !strings.Contains(event.Extension.InnerXML, "VendorMeta") ||
		!strings.Contains(event.Extension.InnerXML, "urn:vendor") {
		t.Errorf("extension = %+v", event.Extension)
	}

	state := desc.Messages[1]
	if !state.IsProperty || state.ParentTopic != "tns1:RuleEngine/ObjectDetector/State" {
		t.Errorf("property message = %+v", state)
	}
	if state.Source != nil || state.Key != nil {
		t.Errorf("absent groups should be nil: source=%+v key=%+v", state.Source, state.Key)
	}
	if state.Data == nil || len(state.Data.SimpleItems) != 1 || state.Data.SimpleItems[0].Name != "State" {
		t.Errorf("property data = %+v", state.Data)
	}
}

func TestGetSupportedRulesParsesMessageDescriptions(t *testing.T) {
	const resp = `<GetSupportedRulesResponse>
		<SupportedRules>
			<RuleContentSchemaLocation>http://example/rules.xsd</RuleContentSchemaLocation>
			<RuleDescription Name="tt:LineDetector">
				<Parameters>
					<SimpleItemDescription Name="Direction" Type="tt:Direction"/>
					<ElementItemDescription Name="Line" Type="tt:Polyline"/>
				</Parameters>
				<Messages IsProperty="true">
					<Source>
						<SimpleItemDescription Name="VideoSourceConfigurationToken" Type="tt:ReferenceToken"/>
					</Source>
					<Data>
						<SimpleItemDescription Name="Crossed" Type="xs:boolean"/>
					</Data>
					<ParentTopic>tns1:RuleEngine/LineDetector/Crossed</ParentTopic>
				</Messages>
			</RuleDescription>
		</SupportedRules>
	</GetSupportedRulesResponse>`

	caller := testutil.NewFakeCaller("http://fake/analytics", func(action, _ string) (string, error) {
		if action != "tan:GetSupportedRules" {
			return "", errors.New("unexpected action " + action)
		}

		return resp, nil
	})

	supported, err := analytics.New(caller).GetSupportedRules(context.Background(), "vac-1")
	if err != nil {
		t.Fatal(err)
	}

	if len(supported.Descriptions) != 1 {
		t.Fatalf("descriptions = %d, want 1", len(supported.Descriptions))
	}
	desc := supported.Descriptions[0]
	if desc.Name != "tt:LineDetector" || len(desc.Parameters) != 2 ||
		desc.Parameters[1].Type != "tt:Polyline" {
		t.Errorf("rule description = %+v", desc)
	}
	if len(desc.Messages) != 1 {
		t.Fatalf("rule messages = %d, want 1", len(desc.Messages))
	}
	msg := desc.Messages[0]
	if !msg.IsProperty || msg.ParentTopic != "tns1:RuleEngine/LineDetector/Crossed" {
		t.Errorf("rule message = %+v", msg)
	}
	if msg.Source == nil || len(msg.Source.SimpleItems) != 1 || msg.Source.SimpleItems[0].Type != "tt:ReferenceToken" {
		t.Errorf("rule source = %+v", msg.Source)
	}
	if msg.Data == nil || len(msg.Data.SimpleItems) != 1 || msg.Data.SimpleItems[0].Name != "Crossed" {
		t.Errorf("rule data = %+v", msg.Data)
	}
}

package metadata_test

import (
	"testing"
	"time"

	"github.com/mickeyzzc/onvif-go/v2/metadata"
)

const membersGolden = `<?xml version="1.0" encoding="UTF-8"?>
<tt:MetadataStream xmlns:tt="http://www.onvif.org/ver10/schema"
	xmlns:wsnt="http://docs.oasis-open.org/wsn/b-2"
	xmlns:wsa="http://www.w3.org/2005/08/addressing">
	<tt:PTZ>
		<tt:PTZStatus>
			<tt:Position>
				<tt:PanTilt x="0.25" y="-0.5" space="http://www.onvif.org/ver10/tptz/PanTiltSpaces/PositionGenericSpace"/>
				<tt:Zoom x="0.75" space="http://www.onvif.org/ver10/tptz/ZoomSpaces/PositionGenericSpace"/>
			</tt:Position>
			<tt:MoveStatus><tt:PanTilt>MOVING</tt:PanTilt><tt:Zoom>IDLE</tt:Zoom></tt:MoveStatus>
			<tt:Error>No error</tt:Error>
			<tt:UtcTime>2026-12-24T10:00:00Z</tt:UtcTime>
			<tt:FieldOfView hfov="60" vfov="40"/>
		</tt:PTZStatus>
	</tt:PTZ>
	<tt:Event>
		<wsnt:NotificationMessage>
			<wsnt:SubscriptionReference><wsa:Address>http://192.0.2.10/sub/1</wsa:Address></wsnt:SubscriptionReference>
			<wsnt:Topic Dialect="http://docs.oasis-open.org/wsn/t-1/TopicExpression/Concrete">tns1:RuleEngine/LineDetector/Crossed</wsnt:Topic>
			<wsnt:ProducerReference><wsa:Address>urn:uuid:producer-1</wsa:Address></wsnt:ProducerReference>
			<wsnt:Message>
				<tt:Message UtcTime="2026-12-24T10:00:01.123Z" PropertyOperation="Changed">
					<tt:Source><tt:SimpleItem Name="VideoSourceConfigurationToken" Value="vsc-1"/></tt:Source>
					<tt:Key><tt:SimpleItem Name="ObjectId" Value="42"/></tt:Key>
					<tt:Data>
						<tt:SimpleItem Name="Crossed" Value="true"/>
						<tt:SimpleItem Name="Score" Value="0.88"/>
					</tt:Data>
				</tt:Message>
			</wsnt:Message>
		</wsnt:NotificationMessage>
		<wsnt:NotificationMessage>
			<wsnt:Topic Dialect="http://docs.oasis-open.org/wsn/t-1/TopicExpression/Concrete">tns1:Device/Trigger/DigitalInput</wsnt:Topic>
			<wsnt:Message UtcTime="2026-12-24T10:00:02Z" PropertyOperation="Initialized">
				<Source><SimpleItem Name="InputToken" Value="in-1"/></Source>
				<Data><SimpleItem Name="LogicalState" Value="true"/></Data>
			</wsnt:Message>
		</wsnt:NotificationMessage>
	</tt:Event>
	<tt:SensorData UtcTime="2026-12-24T10:00:03Z" SensorID="sensor-1">
		<tt:Type>Temperature</tt:Type>
		<tt:Value>23.5</tt:Value>
	</tt:SensorData>
</tt:MetadataStream>`

func TestParsePTZEventSensorData(t *testing.T) {
	stream, err := metadata.Parse([]byte(membersGolden))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	if len(stream.PTZ) != 1 {
		t.Fatalf("PTZ statuses = %d, want 1", len(stream.PTZ))
	}
	status := stream.PTZ[0]
	if status.Position == nil || status.Position.PanTilt == nil || status.Position.PanTilt.X != 0.25 ||
		status.Position.PanTilt.Y != -0.5 || status.Position.PanTilt.Space == "" ||
		status.Position.Zoom == nil || status.Position.Zoom.X != 0.75 || status.Position.Zoom.Space == "" {
		t.Errorf("position = %+v", status.Position)
	}
	if status.MoveStatus == nil || status.MoveStatus.PanTilt != "MOVING" || status.MoveStatus.Zoom != "IDLE" {
		t.Errorf("move status = %+v", status.MoveStatus)
	}
	if status.Error != "No error" {
		t.Errorf("error = %q", status.Error)
	}
	if status.UtcTime.UTC().Format(time.RFC3339) != "2026-12-24T10:00:00Z" {
		t.Errorf("PTZ UtcTime = %v", status.UtcTime)
	}
	if status.FieldOfView == nil || status.FieldOfView.HFOV != 60 || status.FieldOfView.VFOV != 40 {
		t.Errorf("field of view = %+v", status.FieldOfView)
	}

	if len(stream.Events) != 2 {
		t.Fatalf("events = %d, want 2", len(stream.Events))
	}
	first := stream.Events[0]
	if first.Topic != "tns1:RuleEngine/LineDetector/Crossed" ||
		first.TopicDialect != "http://docs.oasis-open.org/wsn/t-1/TopicExpression/Concrete" {
		t.Errorf("topic = %q / %q", first.Topic, first.TopicDialect)
	}
	if first.SubscriptionReference != "http://192.0.2.10/sub/1" ||
		first.ProducerReference != "urn:uuid:producer-1" {
		t.Errorf("references = %q / %q", first.SubscriptionReference, first.ProducerReference)
	}
	if first.Message == nil || first.Message.PropertyOperation != "Changed" ||
		first.Message.UtcTime.UTC().Format(time.RFC3339Nano) != "2026-12-24T10:00:01.123Z" {
		t.Errorf("event message header = %+v", first.Message)
	}
	if len(first.Message.Source) != 1 || first.Message.Source[0].Name != "VideoSourceConfigurationToken" ||
		first.Message.Source[0].Value != "vsc-1" {
		t.Errorf("event source = %+v", first.Message.Source)
	}
	if len(first.Message.Key) != 1 || first.Message.Key[0].Name != "ObjectId" || first.Message.Key[0].Value != "42" {
		t.Errorf("event key = %+v", first.Message.Key)
	}
	if len(first.Message.Data) != 2 || first.Message.Data[1].Name != "Score" || first.Message.Data[1].Value != "0.88" {
		t.Errorf("event data = %+v", first.Message.Data)
	}

	// Single-layer wsnt:Message form (payload fields on the outer element).
	second := stream.Events[1]
	if second.Topic != "tns1:Device/Trigger/DigitalInput" || second.Message == nil ||
		second.Message.PropertyOperation != "Initialized" {
		t.Errorf("single-layer event = %+v", second)
	}
	if len(second.Message.Source) != 1 || second.Message.Source[0].Value != "in-1" ||
		len(second.Message.Data) != 1 || second.Message.Data[0].Name != "LogicalState" || second.Message.Key != nil {
		t.Errorf("single-layer groups = %+v", second.Message)
	}

	if len(stream.SensorData) != 1 {
		t.Fatalf("sensor data = %d, want 1", len(stream.SensorData))
	}
	sensor := stream.SensorData[0]
	if sensor.SensorID != "sensor-1" || sensor.Type != "Temperature" || sensor.Value != 23.5 ||
		sensor.UtcTime.UTC().Format(time.RFC3339) != "2026-12-24T10:00:03Z" {
		t.Errorf("sensor data = %+v", sensor)
	}
}

func TestParseStreamMembersDefaultNamespace(t *testing.T) {
	const doc = `<MetadataStream xmlns="http://www.onvif.org/ver10/schema">
		<PTZ><PTZStatus><UtcTime>2026-12-24T11:00:00Z</UtcTime></PTZStatus></PTZ>
		<SensorData UtcTime="2026-12-24T11:00:01Z" SensorID="s2"><Type>Humidity</Type><Value>45</Value></SensorData>
	</MetadataStream>`

	stream, err := metadata.Parse([]byte(doc))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(stream.PTZ) != 1 || stream.PTZ[0].UtcTime.UTC().Format(time.RFC3339) != "2026-12-24T11:00:00Z" {
		t.Errorf("PTZ = %+v", stream.PTZ)
	}
	if len(stream.SensorData) != 1 || stream.SensorData[0].Type != "Humidity" || stream.SensorData[0].Value != 45 {
		t.Errorf("sensor = %+v", stream.SensorData)
	}
	if len(stream.Frames) != 0 || len(stream.Events) != 0 {
		t.Errorf("unexpected frames/events: %d/%d", len(stream.Frames), len(stream.Events))
	}
}

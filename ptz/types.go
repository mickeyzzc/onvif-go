// Package ptz hosts the PTZ-service (tptz) domain types.
package ptz

import (
	"time"

	"github.com/mickeyzzc/onvif-go/v2/types"
)

// PTZConfiguration represents PTZ configuration.
type PTZConfiguration struct {
	Token                                  string
	Name                                   string
	UseCount                               int
	NodeToken                              string
	DefaultAbsolutePantTiltPositionSpace   string
	DefaultAbsoluteZoomPositionSpace       string
	DefaultRelativePanTiltTranslationSpace string
	DefaultRelativeZoomTranslationSpace    string
	DefaultContinuousPanTiltVelocitySpace  string
	DefaultContinuousZoomVelocitySpace     string
	DefaultPTZSpeed                        *PTZSpeed
	DefaultPTZTimeout                      time.Duration
	PanTiltLimits                          *PanTiltLimits
	ZoomLimits                             *ZoomLimits
}

// PTZSpeed represents PTZ speed.
type PTZSpeed struct {
	PanTilt *Vector2D
	Zoom    *Vector1D
}

// Vector2D represents a 2D vector.
type Vector2D struct {
	X     float64
	Y     float64
	Space string
}

// Vector1D represents a 1D vector.
type Vector1D struct {
	X     float64
	Space string
}

// PanTiltLimits represents pan/tilt limits.
type PanTiltLimits struct {
	Range *Space2DDescription
}

// ZoomLimits represents zoom limits.
type ZoomLimits struct {
	Range *Space1DDescription
}

// Space2DDescription represents 2D space description.
type Space2DDescription struct {
	URI    string
	XRange *types.FloatRange
	YRange *types.FloatRange
}

// Space1DDescription represents 1D space description.
type Space1DDescription struct {
	URI    string
	XRange *types.FloatRange
}

// PTZFilter represents PTZ filter.
type PTZFilter struct {
	Status   bool
	Position bool
}

// PTZStatus represents PTZ status.
type PTZStatus struct {
	Position   *PTZVector
	MoveStatus *PTZMoveStatus
	Error      string
	UTCTime    time.Time
}

// PTZVector represents PTZ position.
type PTZVector struct {
	PanTilt *Vector2D
	Zoom    *Vector1D
}

// PTZMoveStatus represents PTZ movement status.
type PTZMoveStatus struct {
	PanTilt string // IDLE, MOVING, UNKNOWN
	Zoom    string // IDLE, MOVING, UNKNOWN
}

// PTZPreset represents a PTZ preset.
type PTZPreset struct {
	Token       string
	Name        string
	PTZPosition *PTZVector
}

// AuxiliaryData represents auxiliary command data.
type AuxiliaryData string

// PTZSpaces enumerates the coordinate spaces a device supports (part of
// PTZConfigurationOptions and PTZNode).
type PTZSpaces struct {
	AbsolutePanTiltPositionSpace    []Space2DDescription
	AbsoluteZoomPositionSpace       []Space1DDescription
	RelativePanTiltTranslationSpace []Space2DDescription
	RelativeZoomTranslationSpace    []Space1DDescription
	ContinuousPanTiltVelocitySpace  []Space2DDescription
	ContinuousZoomVelocitySpace     []Space1DDescription
}

// PTZConfigurationOptions describes the valid ranges of a PTZ
// configuration (speeds, spaces, timeouts) — the data a UI needs to
// render PTZ controls.
type PTZConfigurationOptions struct {
	Spaces     PTZSpaces
	PTZTimeout time.Duration
}

// PTZNode is a physical or virtual PTZ unit with the spaces it supports.
type PTZNode struct {
	Token                  string
	Name                   string
	FixedHomePosition      bool
	HomeSupported          bool
	SupportedPTZSpaces     *PTZSpaces
	MaximumNumberOfPresets int
	SupportedPresetTour    *PTZPresetTourSupported
}

// PTZPresetTourSupported describes the optional PresetTour capability of a
// PTZ node (tt:PTZPresetTourSupported). A nil SupportedPresetTour on
// PTZNode means the node does not advertise preset tours.
type PTZPresetTourSupported struct {
	MaximumNumberOfPresetTours int
	Operations                 []PresetTourOperation
}

// PresetTourState is the read-only state of a preset tour.
type PresetTourState string

// Preset tour states (tt:PTZPresetTourState).
const (
	PresetTourStateIdle     PresetTourState = "Idle"
	PresetTourStateTouring  PresetTourState = "Touring"
	PresetTourStatePaused   PresetTourState = "Paused"
	PresetTourStateExtended PresetTourState = "Extended"
)

// PresetTourDirection is the travel direction of a preset tour.
type PresetTourDirection string

// Preset tour directions (tt:PTZPresetTourDirection).
const (
	PresetTourDirectionForward  PresetTourDirection = "Forward"
	PresetTourDirectionBackward PresetTourDirection = "Backward"
	PresetTourDirectionExtended PresetTourDirection = "Extended"
)

// PresetTourOperation is an action sent to OperatePresetTour.
type PresetTourOperation string

// Preset tour operations (tt:PTZPresetTourOperation). The ONVIF schema
// defines only Start, Stop, Pause and Extended; a paused tour is resumed
// with Start.
const (
	PresetTourOperationStart    PresetTourOperation = "Start"
	PresetTourOperationStop     PresetTourOperation = "Stop"
	PresetTourOperationPause    PresetTourOperation = "Pause"
	PresetTourOperationExtended PresetTourOperation = "Extended"
	// PresetTourOperationResume is an alias for Start: the schema has no
	// Resume value, so resuming a paused tour sends Start on the wire.
	PresetTourOperationResume = PresetTourOperationStart
)

// PresetTour is one tt:PresetTour — a list of tour spots plus the
// read-only status reported by the device.
type PresetTour struct {
	Token             string
	Name              string
	Status            PresetTourStatus
	AutoStart         bool
	StartingCondition PresetTourStartingCondition
	TourSpots         []PresetTourSpot
}

// PresetTourStatus is the read-only runtime state of a preset tour.
type PresetTourStatus struct {
	State           PresetTourState
	CurrentTourSpot *PresetTourSpot
}

// PresetTourStartingCondition controls how a tour repeats and in which
// direction it advances.
type PresetTourStartingCondition struct {
	RecurringTime     *int
	RecurringDuration time.Duration
	Direction         PresetTourDirection
	RandomPresetOrder bool
}

// PresetTourSpot is one stop of a preset tour: a preset token, the home
// position or an explicit PTZ vector, plus optional speed and stay time.
type PresetTourSpot struct {
	PresetDetail PresetTourPresetDetail
	Speed        *PTZSpeed
	StayTime     time.Duration
}

// PresetTourPresetDetail is the tt:PTZPresetTourPresetDetail choice. Set
// exactly one of PresetToken, Home or PTZPosition.
type PresetTourPresetDetail struct {
	PresetToken string
	Home        *bool
	PTZPosition *PTZVector
}

// DurationRange is a tt:DurationRange: inclusive min/max xs:duration.
type DurationRange struct {
	Min time.Duration
	Max time.Duration
}

// PresetTourOptions describes the device's supported preset-tour options
// (returned by GetPresetTourOptions).
type PresetTourOptions struct {
	AutoStart         bool
	StartingCondition PresetTourStartingConditionOptions
	TourSpot          PresetTourSpotOptions
}

// PresetTourStartingConditionOptions lists the supported starting-condition
// options of a preset tour.
type PresetTourStartingConditionOptions struct {
	RecurringTime     *types.IntRange
	RecurringDuration *DurationRange
	Directions        []PresetTourDirection
}

// PresetTourSpotOptions lists the supported tour-spot options.
type PresetTourSpotOptions struct {
	PresetDetail PresetTourPresetDetailOptions
	StayTime     *DurationRange
}

// PresetTourPresetDetailOptions lists the supported spot location types.
type PresetTourPresetDetailOptions struct {
	PresetTokens         []string
	Home                 *bool
	PanTiltPositionSpace *Space2DDescription
	ZoomPositionSpace    *Space1DDescription
}

// PTZServiceCapabilities reports the optional PTZ operations a device
// supports (attributes of GetServiceCapabilities/Capabilities).
type PTZServiceCapabilities struct {
	EFlip                       bool
	Reverse                     bool
	GetCompatibleConfigurations bool
}

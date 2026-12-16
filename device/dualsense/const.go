package dualsense

import "time"

const (
	DefaultVID       = 0x054C
	DefaultPID       = 0x0CE6
	DefaultPIDDS     = 0x0CE6
	DefaultPIDDSEdge = 0x0DF2
)

const (
	DefaultBatteryStatus = StatusBatteryFull
	DefaultShellColor    = ShellColorBlack
	ShellColorBlack      = "00"
)

const (
	EndpointIn  = 0x84
	EndpointOut = 0x03
)

const (
	ReportIDInput  = 0x01
	ReportIDOutput = 0x02

	HIDClassIN       uint8 = 0xA1
	HIDClassOUT      uint8 = 0x21
	HIDGetReport     uint8 = 0x01
	HIDSetReport     uint8 = 0x09
	ReportTypeInput  uint8 = 0x01
	ReportTypeOutput uint8 = 0x02
	ReportTypeFeat   uint8 = 0x03
)

const (
	FeatureReportCalibration = 0x05
	FeatureReportPairingInfo = 0x09
	FeatureReportFirmware    = 0x20

	FeatureIDCalibration = FeatureReportCalibration
	FeatureIDPairing     = FeatureReportPairingInfo
	FeatureIDFirmware    = FeatureReportFirmware

	OutputReportCountEdge         = 63
	FeatureF2CountEdge            = 52
	ReportCountOffsetFromReportID = 2
)

const (
	InputReportSize   = 64
	OutputReportSize  = 64
	InputStateSize    = 33
	TriggerParamsSize = 10
	OutputStateSize   = 9 + 2*(TriggerParamsSize+1)
)

const (
	OutputReportOffsetUpdateFlags1    = 1
	OutputReportOffsetUpdateFlags2    = 2
	OutputReportOffsetRumbleSmall     = 3
	OutputReportOffsetRumbleLarge     = 4
	OutputReportOffsetTriggerR2Mode   = 11
	OutputReportOffsetTriggerR2Params = 12
	OutputReportOffsetTriggerL2Mode   = 22
	OutputReportOffsetTriggerL2Params = 23
	OutputReportOffsetUpdateFlags3    = 39
	OutputReportOffsetPlayerLeds      = 44
	OutputReportOffsetLedRed          = 45
	OutputReportOffsetLedGreen        = 46
	OutputReportOffsetLedBlue         = 47
)

const InputReportOffsetConnectState = 54

// Trigger effect modes.
const (
	TriggerModeSimpleFeedback  uint8 = 0x01
	TriggerModeSimpleWeapon    uint8 = 0x02
	TriggerModeOff             uint8 = 0x05
	TriggerModeSimpleVibration uint8 = 0x06
	TriggerModeLimitedFeedback uint8 = 0x11
	TriggerModeLimitedWeapon   uint8 = 0x12
	TriggerModeFeedback        uint8 = 0x21
	TriggerModeBow             uint8 = 0x22
	TriggerModeGalloping       uint8 = 0x23
	TriggerModeWeapon          uint8 = 0x25
	TriggerModeVibration       uint8 = 0x26
	TriggerModeMachine         uint8 = 0x27
	TriggerModeCalibration     uint8 = 0xFC
	TriggerModeDebugFD         uint8 = 0xFD
	TriggerModeDebugFE         uint8 = 0xFE
)

const (
	TriggerEffectNone      uint8 = 0x00
	TriggerEffectFeedback  uint8 = 0x01
	TriggerEffectWeapon    uint8 = 0x02
	TriggerEffectVibration uint8 = 0x03
)

const (
	TriggerStatusFeedbackNoLoad      uint8 = 0x00
	TriggerStatusFeedbackLoadApplied uint8 = 0x01
)

const (
	TriggerStatusWeaponReady  uint8 = 0x00
	TriggerStatusWeaponFiring uint8 = 0x01
	TriggerStatusWeaponFired  uint8 = 0x02
)

const (
	TriggerStatusVibrationOff uint8 = 0x00
	TriggerStatusVibrationOn  uint8 = 0x01
)

const (
	TriggerZoneCount = 10

	triggerBitsPerStrength = 3
	triggerStrengthMask    = 0x07
	triggerFrequencyParam  = 8
)

const (
	UpdateFlag1Rumble           uint8 = 0x01
	UpdateFlag1HapticsSelect    uint8 = 0x02
	UpdateFlag1TriggerR2        uint8 = 0x04
	UpdateFlag1TriggerL2        uint8 = 0x08
	UpdateFlag1SpeakerVolume    uint8 = 0x20
	UpdateFlag1MicrophoneVolume uint8 = 0x40
	UpdateFlag1AudioControl     uint8 = 0x80
)

const (
	UpdateFlag2MicMuteLed       uint8 = 0x01
	UpdateFlag2PowerSaveControl uint8 = 0x02
	UpdateFlag2Led              uint8 = 0x04
	UpdateFlag2PlayerLeds       uint8 = 0x10
	UpdateFlag2AudioControl2    uint8 = 0x80
)

const (
	UpdateFlag3ImprovedRumble uint8 = 0x04
)

const (
	ButtonSquare   uint32 = 0x00000010
	ButtonCross    uint32 = 0x00000020
	ButtonCircle   uint32 = 0x00000040
	ButtonTriangle uint32 = 0x00000080

	ButtonL1      uint32 = 0x00000100
	ButtonR1      uint32 = 0x00000200
	ButtonL2      uint32 = 0x00000400
	ButtonR2      uint32 = 0x00000800
	ButtonCreate  uint32 = 0x00001000
	ButtonOptions uint32 = 0x00002000
	ButtonL3      uint32 = 0x00004000
	ButtonR3      uint32 = 0x00008000

	ButtonPS            uint32 = 0x00010000
	ButtonTouchpadClick uint32 = 0x00020000
	ButtonMicMute       uint32 = 0x00040000

	// DualSense Edge function buttons and back paddles.
	ButtonExtraR2 uint32 = 0x00080000
	ButtonExtraL2 uint32 = 0x00100000
	ButtonExtraR1 uint32 = 0x00200000
	ButtonExtraL1 uint32 = 0x00400000
	ButtonExtraL3 uint32 = 0x00800000
)

const (
	DPadUp    = 0x01
	DPadDown  = 0x02
	DPadLeft  = 0x04
	DPadRight = 0x08
)

const (
	DPadUSBUp        = 0x00
	DPadUSBUpRight   = 0x01
	DPadUSBRight     = 0x02
	DPadUSBDownRight = 0x03
	DPadUSBDown      = 0x04
	DPadUSBDownLeft  = 0x05
	DPadUSBLeft      = 0x06
	DPadUSBUpLeft    = 0x07
	DPadUSBNeutral   = 0x08
	DPadMask         = 0x0F
)

const (
	TouchpadMinX uint16 = 0
	TouchpadMaxX uint16 = 1919
	TouchpadMinY uint16 = 0
	TouchpadMaxY uint16 = 1079

	TouchInactiveMask uint8 = 0x80
	touchIDMask       uint8 = 0x7F

	touchTimestampUnit = 683 * time.Microsecond
	touchScanInterval  = 5 * time.Millisecond
)

const (
	StatusBatteryFull uint8 = 0x2A
	StatusDefault     uint8 = StatusBatteryFull
)

const (
	ConnectStateHeadphones uint8 = 0x01
	ConnectStateMicrophone uint8 = 0x02
	ConnectStateUSB        uint8 = 0x08
	TriggerStatusNeutral   uint8 = 0x09
	EdgeActiveProfile      uint8 = 0x10
)

const (
	OutOffsetReportID    = 0
	OutOffsetValidFlag0  = OutputReportOffsetUpdateFlags1
	OutOffsetValidFlag1  = OutputReportOffsetUpdateFlags2
	OutOffsetRumbleSmall = OutputReportOffsetRumbleSmall
	OutOffsetRumbleLarge = OutputReportOffsetRumbleLarge
	OutOffsetValidFlag2  = OutputReportOffsetUpdateFlags3
	OutOffsetPlayerLeds  = OutputReportOffsetPlayerLeds
	OutOffsetLedRed      = OutputReportOffsetLedRed
	OutOffsetLedGreen    = OutputReportOffsetLedGreen
	OutOffsetLedBlue     = OutputReportOffsetLedBlue
)

const (
	DefaultLedRed   = 0x00
	DefaultLedGreen = 0x00
	DefaultLedBlue  = 0x80
)

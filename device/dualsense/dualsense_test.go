package dualsense_test

import (
	"context"
	"encoding/binary"
	"testing"
	"time"

	"github.com/Alia5/VIIPER/device/dualsense"
	"github.com/Alia5/VIIPER/usbip"
	"github.com/stretchr/testify/assert"
)

func TestInputReports(t *testing.T) {
	tests := []struct {
		name     string
		state    dualsense.InputState
		validate func(t *testing.T, got []byte)
	}{
		{
			name:  "neutral defaults",
			state: dualsense.InputState{},
			validate: func(t *testing.T, got []byte) {
				assert.Len(t, got, dualsense.InputReportSize)
				assert.Equal(t, byte(dualsense.ReportIDInput), got[0])
				assert.Equal(t, byte(0x80), got[1])
				assert.Equal(t, byte(0x80), got[2])
				assert.Equal(t, byte(0x80), got[3])
				assert.Equal(t, byte(0x80), got[4])
				assert.Equal(t, byte(dualsense.DPadUSBNeutral), got[8]&0x0F)
				assert.Equal(t, byte(dualsense.TouchInactiveMask), got[33])
				assert.Equal(t, byte(dualsense.TouchInactiveMask), got[37])
				assert.Equal(t, byte(dualsense.TriggerStatusNeutral), got[42])
				assert.Equal(t, byte(dualsense.TriggerStatusNeutral), got[43])
				assert.Equal(t, byte(dualsense.StatusDefault), got[53])
				assert.Equal(t, byte(dualsense.ConnectStateUSB), got[dualsense.InputReportOffsetConnectState])
			},
		},
		{
			name: "buttons axes touch sensors",
			state: dualsense.InputState{
				Buttons:      dualsense.ButtonCross | dualsense.ButtonL1 | dualsense.ButtonPS | dualsense.ButtonTouchpadClick,
				DPad:         dualsense.DPadUp | dualsense.DPadRight,
				L2:           12,
				R2:           34,
				Touch1X:      1234,
				Touch1Y:      987,
				Touch1Active: true,
				Touch2X:      456,
				Touch2Y:      321,
				Touch2Active: true,
				GyroX:        111,
				GyroY:        -222,
				GyroZ:        333,
				AccelX:       -444,
				AccelY:       555,
				AccelZ:       -666,
			},
			validate: func(t *testing.T, got []byte) {
				assert.Equal(t, byte(12), got[5])
				assert.Equal(t, byte(34), got[6])
				assert.Equal(t, byte(dualsense.DPadUSBUpRight)|0x20, got[8])
				assert.Equal(t, byte(0x0D), got[9])
				assert.Equal(t, byte(0x03), got[10])
				assert.Equal(t, uint32(1), binary.LittleEndian.Uint32(got[12:16]))
				assert.Equal(t, uint16(111), binary.LittleEndian.Uint16(got[16:18]))
				assert.Equal(t, uint16(0xff22), binary.LittleEndian.Uint16(got[18:20]))
				assert.Equal(t, uint16(333), binary.LittleEndian.Uint16(got[20:22]))
				assert.Equal(t, uint16(0xfe44), binary.LittleEndian.Uint16(got[22:24]))
				assert.Equal(t, uint16(555), binary.LittleEndian.Uint16(got[24:26]))
				assert.Equal(t, uint16(0xfd66), binary.LittleEndian.Uint16(got[26:28]))
				assert.Equal(t, byte(0x00), got[33])
				assert.Equal(t, byte(1234&0xFF), got[34])
				assert.Equal(t, byte((1234>>8)&0x0F)|byte((987&0x0F)<<4), got[35])
				assert.Equal(t, byte(987>>4), got[36])
				assert.Equal(t, byte(0x01), got[37])
				assert.Equal(t, byte(456&0xFF), got[38])
				assert.Equal(t, byte((456>>8)&0x0F)|byte((321&0x0F)<<4), got[39])
				assert.Equal(t, byte(321>>4), got[40])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dev, err := dualsense.New(nil)
			if !assert.NoError(t, err) {
				return
			}
			dev.UpdateInputState(&tt.state)
			got := dev.HandleTransfer(gateTestCtx(), 4, usbip.DirIn, nil)
			tt.validate(t, got)
		})
	}
}

func TestFeedback(t *testing.T) {
	dev, err := dualsense.New(nil)
	if !assert.NoError(t, err) {
		return
	}

	var got dualsense.OutputState
	dev.SetOutputCallback(func(out dualsense.OutputState) {
		got = out
	})

	cmd := make([]byte, dualsense.OutputReportSize)
	cmd[0] = dualsense.ReportIDOutput
	cmd[dualsense.OutputReportOffsetUpdateFlags1] = dualsense.UpdateFlag1Rumble | dualsense.UpdateFlag1TriggerR2
	cmd[dualsense.OutputReportOffsetUpdateFlags2] = dualsense.UpdateFlag2Led | dualsense.UpdateFlag2PlayerLeds
	cmd[dualsense.OutputReportOffsetUpdateFlags3] = dualsense.UpdateFlag3ImprovedRumble
	cmd[dualsense.OutputReportOffsetRumbleSmall] = 0x12
	cmd[dualsense.OutputReportOffsetRumbleLarge] = 0xFE
	cmd[dualsense.OutputReportOffsetPlayerLeds] = 0x04
	cmd[dualsense.OutputReportOffsetLedRed] = 0x01
	cmd[dualsense.OutputReportOffsetLedGreen] = 0x02
	cmd[dualsense.OutputReportOffsetLedBlue] = 0x03
	cmd[dualsense.OutputReportOffsetTriggerR2Mode] = dualsense.TriggerModeFeedback
	cmd[dualsense.OutputReportOffsetTriggerR2Params] = 0xFF
	cmd[dualsense.OutputReportOffsetTriggerR2Params+1] = 0x03
	cmd[dualsense.OutputReportOffsetTriggerR2Params+2] = 0x07

	_, handled := dev.HandleControl(0x21, 0x09, uint16(0x0200|dualsense.ReportIDOutput), 0, uint16(len(cmd)), cmd)
	if !assert.True(t, handled) {
		return
	}
	assert.Equal(t, dualsense.OutputState{
		UpdateFlags1:    dualsense.UpdateFlag1Rumble | dualsense.UpdateFlag1TriggerR2,
		UpdateFlags2:    dualsense.UpdateFlag2Led | dualsense.UpdateFlag2PlayerLeds,
		UpdateFlags3:    dualsense.UpdateFlag3ImprovedRumble,
		RumbleSmall:     0x12,
		RumbleLarge:     0xFE,
		LedRed:          0x01,
		LedGreen:        0x02,
		LedBlue:         0x03,
		PlayerLeds:      0x04,
		TriggerR2Mode:   dualsense.TriggerModeFeedback,
		TriggerR2Params: [dualsense.TriggerParamsSize]uint8{0xFF, 0x03, 0x07},
	}, got)

	// Verify adaptive trigger status is reflected in subsequent input reports.
	dev.UpdateInputState(&dualsense.InputState{R2: 128})
	in := dev.HandleTransfer(gateTestCtx(), 4, usbip.DirIn, nil)
	assert.Equal(t, byte(dualsense.TriggerStatusNeutral|(dualsense.TriggerStatusFeedbackLoadApplied<<4)), in[42])
	assert.Equal(t, byte(dualsense.TriggerEffectFeedback), in[48]&0x0F)

	// Verify 31-byte binary wire round-trip.
	wire, err := got.MarshalBinary()
	if assert.NoError(t, err) {
		assert.Len(t, wire, dualsense.OutputStateSize)
		var decoded dualsense.OutputState
		assert.NoError(t, decoded.UnmarshalBinary(wire))
		assert.Equal(t, got, decoded)
	}
}

func TestEdgeVariant(t *testing.T) {
	dev, err := dualsense.NewEdge(nil)
	if !assert.NoError(t, err) {
		return
	}
	assert.Equal(t, uint16(dualsense.DefaultPIDDSEdge), dev.GetDescriptor().Device.IDProduct)
	assert.Equal(t, "DualSense Edge Wireless Controller", dev.GetDescriptor().Strings[2])
	assert.NotEmpty(t, dev.GetDescriptor().Interfaces[0].HID.ReportRaw)

	dev.UpdateInputState(&dualsense.InputState{
		Buttons:      dualsense.ButtonExtraL1 | dualsense.ButtonExtraR1,
		Touch1X:      100,
		Touch1Y:      200,
		Touch1Active: true,
		Touch2X:      300,
		Touch2Y:      400,
		Touch2Active: true,
	})
	got := dev.HandleTransfer(gateTestCtx(), 4, usbip.DirIn, nil)
	assert.Len(t, got, dualsense.InputReportSize)
	assert.Equal(t, byte(0x60), got[10]) // ExtraR1 (0x20) | ExtraL1 (0x40)
	assert.Equal(t, byte(0x00), got[33])
	assert.Equal(t, byte(0x01), got[37])
	assert.Equal(t, byte(dualsense.EdgeActiveProfile), got[49])
	assert.Equal(t, byte(dualsense.ConnectStateUSB), got[dualsense.InputReportOffsetConnectState])

	// Edge accepts unknown feature report GET/SET.
	feat, ok := dev.HandleControl(0xA1, 0x01, 0x0360, 0, 64, nil)
	assert.True(t, ok)
	assert.Len(t, feat, 64)
	assert.Equal(t, byte(0x60), feat[0])
}

// gateTestCtx returns a context with a short deadline so gated interrupt-IN
// HandleTransfer calls in tests never block: a signalled input gate completes
// immediately (GateFresh), an unsignalled one completes at the deadline
// (GateDeadline) — both build a report from current state. (Port of upstream
// data-driven completion, 7e33d2d3.)
func gateTestCtx() context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	_ = cancel
	return ctx
}

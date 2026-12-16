package dualsensefull_test

import (
	"context"
	"testing"

	"github.com/Alia5/VIIPER/device/dualsense"
	dualsensefull "github.com/Alia5/VIIPER/device/dualsense/full"
	"github.com/Alia5/VIIPER/usbip"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewAndAudioCallbacks(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ds, err := dualsensefull.New(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, uint16(dualsense.DefaultPIDDS), ds.GetDescriptor().Device.IDProduct)

	edge, err := dualsensefull.NewEdge(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, uint16(dualsense.DefaultPIDDSEdge), edge.GetDescriptor().Device.IDProduct)

	var gotAudio []byte
	ds.SetAudioOutputCallback(func(pcm []byte) {
		gotAudio = append([]byte(nil), pcm...)
	})
	ds.HandleTransfer(ctx, 1, usbip.DirOut, []byte{1, 2, 3, 4})
	assert.Equal(t, []byte{1, 2, 3, 4}, gotAudio)

	var gotOut dualsensefull.OutputState
	ds.SetOutputCallback(func(out dualsensefull.OutputState) {
		gotOut = out
	})
	raw := make([]byte, dualsense.OutputReportSize)
	raw[0] = dualsense.ReportIDOutput
	raw[dualsense.OutputReportOffsetUpdateFlags1] = dualsense.UpdateFlag1Rumble | dualsense.UpdateFlag1SpeakerVolume
	raw[dualsense.OutputReportOffsetRumbleSmall] = 0x33
	raw[dualsensefull.OutputReportOffsetSpeakerVolume] = 0x7F
	ds.HandleTransfer(ctx, dualsense.EndpointOut, usbip.DirOut, raw)
	assert.Equal(t, byte(0x33), gotOut.RumbleSmall)
	assert.Equal(t, byte(0x7F), gotOut.SpeakerVolume)

	wire, err := gotOut.MarshalBinary()
	require.NoError(t, err)
	assert.Len(t, wire, dualsensefull.OutputStateSize)
	var decoded dualsensefull.OutputState
	require.NoError(t, decoded.UnmarshalBinary(wire))
	assert.Equal(t, gotOut, decoded)
}

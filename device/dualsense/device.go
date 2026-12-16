package dualsense

import (
	"context"
	"encoding/binary"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Alia5/VIIPER/device"
	"github.com/Alia5/VIIPER/usb"
	"github.com/Alia5/VIIPER/usb/hid"
	"github.com/Alia5/VIIPER/usbip"
)

type DualSense struct {
	gate *device.InputGate
	// inputState is stored by value: retaining a caller pointer forced a
	// heap allocation per UpdateInputState call at input rate.
	inputState InputState
	metaState  MetaState
	stateMu    sync.Mutex
	timeMu     sync.Mutex
	outputFunc func(OutputState)
	descriptor usb.Descriptor
	now        func() time.Time
	edge       bool

	triggerR2  TriggerState
	triggerL2  TriggerState
	triggerMtx sync.Mutex

	usbPacketCounter uint32
	packetSequence   uint32
	nextTouchID      uint8
	touchIDs         [2]uint8
	touchWasActive   [2]bool
	touchTimestamp   uint8
	timestampBase    time.Time
}

func New(o *device.CreateOptions) (*DualSense, error) {
	return newDualSense(o, false)
}

func NewEdge(o *device.CreateOptions) (*DualSense, error) {
	return newDualSense(o, true)
}

func newDualSense(o *device.CreateOptions, edge bool) (*DualSense, error) {
	meta := MetaState{
		BatteryStatus: DefaultBatteryStatus,
		ShellColor:    DefaultShellColor,
	}
	if o != nil && o.DeviceSpecific != nil {
		meta.UpdateFromMap(o.DeviceSpecific)
	}
	nowFn := time.Now
	d := &DualSense{
		gate: device.NewInputGate(),
		inputState: InputState{
			AccelX: DefaultAccelXRaw,
			AccelY: DefaultAccelYRaw,
			AccelZ: DefaultAccelZRaw,
		},
		metaState:     meta,
		descriptor:    defaultDescriptor,
		now:           nowFn,
		edge:          edge,
		timestampBase: nowFn(),
	}
	if edge {
		d.descriptor.Device.IDProduct = DefaultPIDDSEdge
		stringsCopy := make(map[uint8]string, len(d.descriptor.Strings))
		for k, v := range d.descriptor.Strings {
			stringsCopy[k] = v
		}
		stringsCopy[2] = "DualSense Edge Wireless Controller"
		d.descriptor.Strings = stringsCopy

		ifacesCopy := make([]usb.InterfaceConfig, len(d.descriptor.Interfaces))
		copy(ifacesCopy, d.descriptor.Interfaces)
		hidCopy := *ifacesCopy[0].HID
		hidCopy.ReportRaw = ds5EdgeHIDDescriptor
		ifacesCopy[0].HID = &hidCopy
		d.descriptor.Interfaces = ifacesCopy
	}
	if o != nil {
		if o.IdVendor != nil {
			d.descriptor.Device.IDVendor = *o.IdVendor
		}
		if o.IdProduct != nil {
			d.descriptor.Device.IDProduct = *o.IdProduct
		}
	}
	return d, nil
}

func (d *DualSense) SetOutputCallback(f func(OutputState)) {
	d.outputFunc = f
}

func (d *DualSense) UpdateMetaState(m MetaState) {
	d.stateMu.Lock()
	d.metaState = m
	d.stateMu.Unlock()
	d.gate.Signal()
}

func (d *DualSense) GetMetaState() MetaState {
	d.stateMu.Lock()
	defer d.stateMu.Unlock()
	return d.metaState
}

func (d *DualSense) UpdateInputState(state *InputState) {
	d.stateMu.Lock()
	if state == nil {
		d.inputState = InputState{}
	} else {
		d.inputState = *state
	}
	d.stateMu.Unlock()
	d.gate.Signal()
}

func (d *DualSense) HandleTransfer(ctx context.Context, ep uint32, dir uint32, out []byte) []byte {
	if dir == usbip.DirIn {
		switch ep {
		case 4:
			if device.GateCancelled == d.gate.Wait(ctx) {
				return nil
			}
			d.stateMu.Lock()
			st := d.inputState
			meta := d.metaState
			d.stateMu.Unlock()
			return d.buildUSBInputReport(st, meta)
		default:
			return nil
		}
	}

	if dir == usbip.DirOut && ep == 3 {
		d.handleOutputReport(out)
	}

	return nil
}

func (d *DualSense) HandleControl(bmRequestType, bRequest uint8, wValue, _ uint16, wLength uint16, data []byte) ([]byte, bool) {
	const (
		hidGetReport = 0x01
		hidSetReport = 0x09

		reportTypeInput   = 0x01
		reportTypeOutput  = 0x02
		reportTypeFeature = 0x03
	)

	reportType := uint8(wValue >> 8)
	reportID := uint8(wValue & 0xFF)

	if bmRequestType == 0xA1 && bRequest == hidGetReport {
		if reportType == reportTypeInput && reportID == ReportIDInput {
			d.stateMu.Lock()
			st := d.inputState
			meta := d.metaState
			d.stateMu.Unlock()
			report := d.buildUSBInputReport(st, meta)
			if wLength > 0 && int(wLength) < len(report) {
				return report[:wLength], true
			}
			return report, true
		}

		if reportType == reportTypeFeature {
			resp := d.featureResponse(reportID, wLength)
			if resp == nil {
				return nil, false
			}
			if wLength > 0 && int(wLength) < len(resp) {
				return resp[:wLength], true
			}
			return resp, true
		}
	}

	if bmRequestType == 0x21 && bRequest == hidSetReport {
		if reportType == reportTypeOutput && reportID == ReportIDOutput {
			d.handleOutputReport(data)
			return nil, true
		}
		if reportType == reportTypeFeature {
			return nil, true
		}
	}

	slog.Warn("Unsupported control request",
		"bmRequestType", bmRequestType,
		"bRequest", bRequest)

	return nil, false
}

func (d *DualSense) GetDescriptor() *usb.Descriptor {
	return &d.descriptor
}

func (d *DualSense) GetDeviceSpecificArgs() map[string]any {
	d.stateMu.Lock()
	meta := d.metaState
	d.stateMu.Unlock()
	return meta.ToMap()
}

func (d *DualSense) buildUSBInputReport(s InputState, m MetaState) []byte {
	b := make([]byte, InputReportSize)
	b[0] = ReportIDInput
	b[1] = uint8(int16(s.LX) + 128)
	b[2] = uint8(int16(s.LY) + 128)
	b[3] = uint8(int16(s.RX) + 128)
	b[4] = uint8(int16(s.RY) + 128)
	b[5] = s.L2
	b[6] = s.R2
	b[7] = uint8(atomic.AddUint32(&d.usbPacketCounter, 1))

	packetSeq := atomic.AddUint32(&d.packetSequence, 1)
	binary.LittleEndian.PutUint32(b[12:16], packetSeq)

	usbDPad := uint8(DPadUSBNeutral)
	if s.DPad&DPadUp != 0 && s.DPad&DPadRight != 0 {
		usbDPad = DPadUSBUpRight
	} else if s.DPad&DPadUp != 0 && s.DPad&DPadLeft != 0 {
		usbDPad = DPadUSBUpLeft
	} else if s.DPad&DPadDown != 0 && s.DPad&DPadRight != 0 {
		usbDPad = DPadUSBDownRight
	} else if s.DPad&DPadDown != 0 && s.DPad&DPadLeft != 0 {
		usbDPad = DPadUSBDownLeft
	} else if s.DPad&DPadUp != 0 {
		usbDPad = DPadUSBUp
	} else if s.DPad&DPadDown != 0 {
		usbDPad = DPadUSBDown
	} else if s.DPad&DPadLeft != 0 {
		usbDPad = DPadUSBLeft
	} else if s.DPad&DPadRight != 0 {
		usbDPad = DPadUSBRight
	}

	b[8] = (usbDPad & DPadMask) | (uint8(s.Buttons) & 0xF0)
	buttons1 := uint8(s.Buttons >> 8)
	if s.L2 > 0 {
		buttons1 |= uint8(ButtonL2 >> 8)
	}
	if s.R2 > 0 {
		buttons1 |= uint8(ButtonR2 >> 8)
	}
	b[9] = buttons1
	b[10] = uint8(s.Buttons >> 16)
	b[11] = uint8(s.Buttons >> 24)

	binary.LittleEndian.PutUint16(b[16:18], uint16(s.GyroX))
	binary.LittleEndian.PutUint16(b[18:20], uint16(s.GyroY))
	binary.LittleEndian.PutUint16(b[20:22], uint16(s.GyroZ))
	binary.LittleEndian.PutUint16(b[22:24], uint16(s.AccelX))
	binary.LittleEndian.PutUint16(b[24:26], uint16(s.AccelY))
	binary.LittleEndian.PutUint16(b[26:28], uint16(s.AccelZ))

	d.timeMu.Lock()
	elapsed := d.now().Sub(d.timestampBase)
	if elapsed < 0 {
		elapsed = 0
	}
	ts := uint32(elapsed.Microseconds() * 3)
	touchedInLastReport := d.touchWasActive[0] || d.touchWasActive[1]
	b[33] = d.touchContactByte(0, s.Touch1Active)
	encodeTouchCoords(b[34:37], s.Touch1X, s.Touch1Y)
	b[37] = d.touchContactByte(1, s.Touch2Active)
	encodeTouchCoords(b[38:41], s.Touch2X, s.Touch2Y)
	if s.Touch1Active || s.Touch2Active || touchedInLastReport {
		lastTouchScan := elapsed.Truncate(touchScanInterval)
		d.touchTimestamp = uint8(lastTouchScan / touchTimestampUnit)
	}
	b[41] = d.touchTimestamp
	d.timeMu.Unlock()

	binary.LittleEndian.PutUint32(b[28:32], ts)

	d.triggerMtx.Lock()
	effectR2, statusR2 := d.triggerR2.Decode(s.R2)
	effectL2, statusL2 := d.triggerL2.Decode(s.L2)
	d.triggerMtx.Unlock()

	b[42] = TriggerStatusNeutral | statusR2<<4
	b[43] = TriggerStatusNeutral | statusL2<<4
	b[48] = effectR2 | effectL2<<4

	if d.edge {
		b[49] = EdgeActiveProfile
	} else {
		binary.LittleEndian.PutUint32(b[49:53], ts)
	}
	if m.BatteryStatus == 0 {
		b[53] = StatusDefault
	} else {
		b[53] = m.BatteryStatus
	}
	b[InputReportOffsetConnectState] = ConnectStateUSB
	if m.HeadphonesConnected {
		b[InputReportOffsetConnectState] |= ConnectStateHeadphones
	}
	if m.MicrophoneConnected {
		b[InputReportOffsetConnectState] |= ConnectStateMicrophone
	}

	return b
}

func (d *DualSense) touchContactByte(finger int, active bool) uint8 {
	if active && !d.touchWasActive[finger] {
		d.touchIDs[finger] = d.nextTouchID
		d.nextTouchID = (d.nextTouchID + 1) & touchIDMask
	}
	d.touchWasActive[finger] = active
	if active {
		return d.touchIDs[finger]
	}
	return d.touchIDs[finger] | TouchInactiveMask
}

func encodeTouchCoords(b []byte, x, y uint16) {
	if x > TouchpadMaxX {
		x = TouchpadMaxX
	}
	if y > TouchpadMaxY {
		y = TouchpadMaxY
	}
	b[0] = uint8(x & 0xFF)
	b[1] = uint8((x>>8)&0x0F) | uint8((y&0x0F)<<4)
	b[2] = uint8(y >> 4)
}

func (d *DualSense) handleOutputReport(data []byte) {
	if len(data) == 0 {
		return
	}
	if len(data) > 1 && data[0] == 0x00 {
		data = data[1:]
	}
	if len(data) <= OutputReportOffsetLedBlue || data[OutOffsetReportID] != ReportIDOutput {
		return
	}
	state := ParseOutputReport(data)

	d.triggerMtx.Lock()
	if state.UpdateFlags1&UpdateFlag1TriggerR2 != 0 {
		d.triggerR2 = TriggerState{Effect: state.TriggerR2()}
	}
	if state.UpdateFlags1&UpdateFlag1TriggerL2 != 0 {
		d.triggerL2 = TriggerState{Effect: state.TriggerL2()}
	}
	d.triggerMtx.Unlock()

	if d.outputFunc != nil {
		d.outputFunc(state)
	}
}

func (d *DualSense) featureResponse(reportID uint8, wLength uint16) []byte {
	switch reportID {
	case FeatureReportCalibration:
		resp := make([]byte, len(featureReport05))
		copy(resp, featureReport05[:])
		return resp
	case FeatureReportPairingInfo:
		resp := make([]byte, len(featureReport09))
		copy(resp, featureReport09[:])
		return resp
	case FeatureReportFirmware:
		resp := make([]byte, len(featureReport20))
		copy(resp, featureReport20[:])
		return resp
	default:
		if !d.edge {
			return nil
		}
		size := int(wLength)
		if size <= 0 {
			size = 64
		}
		buf := make([]byte, size)
		buf[0] = reportID
		return buf
	}
}

// Stock feature report responses matching BMI323 calibration (16.384 LSB/dps, 8192 LSB/g).
var featureReport05 = [41]byte{
	0x05,       // Report ID
	0x00, 0x00, // Gyro Pitch Bias
	0x00, 0x00, // Gyro Yaw Bias
	0x00, 0x00, // Gyro Roll Bias
	0x00, 0x20, // Gyro Pitch Plus  (8192)
	0x00, 0xE0, // Gyro Pitch Minus (-8192)
	0x00, 0x20, // Gyro Yaw Plus    (8192)
	0x00, 0xE0, // Gyro Yaw Minus   (-8192)
	0x00, 0x20, // Gyro Roll Plus   (8192)
	0x00, 0xE0, // Gyro Roll Minus  (-8192)
	0xF4, 0x01, // Gyro Speed Plus  (500 dps)
	0xF4, 0x01, // Gyro Speed Minus (500 dps)
	0x00, 0x20, // Accel X Plus     (8192 = +1g)
	0x00, 0xE0, // Accel X Minus    (-8192 = -1g)
	0x00, 0x20, // Accel Y Plus     (8192)
	0x00, 0xE0, // Accel Y Minus    (-8192)
	0x00, 0x20, // Accel Z Plus     (8192)
	0x00, 0xE0, // Accel Z Minus    (-8192)
	0x0B, 0x00,
	0x00, 0x00,
	0x00, 0x00,
}

var featureReport09 = [20]byte{
	0x09,                               // Report ID
	0x74, 0xE7, 0xD6, 0x3A, 0x53, 0x35, // MAC address
	0x08, 0x25,
	0x00, 0x1E, 0x00,
	0xEE, 0x74, 0xD0, 0xBC,
	0x00, 0x00, 0x00, 0x00,
}

var featureReport20 = [64]byte{
	0x20,                                     // Report ID
	0x4A, 0x75, 0x6E, 0x20, 0x31, 0x39, 0x20, // "Jun 19 "
	0x32, 0x30, 0x32, 0x33, // "2023"
	0x31, 0x34, 0x3A, 0x34, 0x37, 0x3A, 0x33, 0x34, // "14:47:34"
	0x03, 0x00, 0x44, 0x00, 0x08, 0x02, 0x00, 0x01,
	0x36, 0x00, 0x00, 0x01, 0xC1, 0xC8, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x54, 0x01, 0x00, 0x00, 0x14, 0x00, 0x00, 0x00,
	0x0B, 0x00, 0x01, 0x00, 0x06, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x00,
}

// HID report descriptor for DualSense Edge USB mode (includes Edge feature reports 0x60-0x7B).
var ds5EdgeHIDDescriptor = []byte{
	0x05, 0x01, 0x09, 0x05, 0xA1, 0x01,
	0x85, 0x01, 0x09, 0x30, 0x09, 0x31, 0x09, 0x32, 0x09, 0x35, 0x09, 0x33, 0x09, 0x34,
	0x15, 0x00, 0x26, 0xFF, 0x00, 0x75, 0x08, 0x95, 0x06, 0x81, 0x02,
	0x06, 0x00, 0xFF, 0x09, 0x20, 0x95, 0x01, 0x81, 0x02,
	0x05, 0x01, 0x09, 0x39, 0x15, 0x00, 0x25, 0x07, 0x35, 0x00, 0x46, 0x3B, 0x01, 0x65, 0x14, 0x75, 0x04, 0x95, 0x01, 0x81, 0x42,
	0x65, 0x00, 0x05, 0x09, 0x19, 0x01, 0x29, 0x0F, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x0F, 0x81, 0x02,
	0x06, 0x00, 0xFF, 0x09, 0x21, 0x95, 0x0D, 0x81, 0x02,
	0x06, 0x00, 0xFF, 0x09, 0x22, 0x15, 0x00, 0x26, 0xFF, 0x00, 0x75, 0x08, 0x95, 0x34, 0x81, 0x02,
	0x85, 0x02, 0x09, 0x23, 0x95, 0x3F, 0x91, 0x02,
	0x85, 0x05, 0x09, 0x33, 0x95, 0x28, 0xB1, 0x02,
	0x85, 0x08, 0x09, 0x34, 0x95, 0x2F, 0xB1, 0x02,
	0x85, 0x09, 0x09, 0x24, 0x95, 0x13, 0xB1, 0x02,
	0x85, 0x0A, 0x09, 0x25, 0x95, 0x1A, 0xB1, 0x02,
	0x85, 0x20, 0x09, 0x26, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0x21, 0x09, 0x27, 0x95, 0x04, 0xB1, 0x02,
	0x85, 0x22, 0x09, 0x40, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0x80, 0x09, 0x28, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0x81, 0x09, 0x29, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0x82, 0x09, 0x2A, 0x95, 0x09, 0xB1, 0x02,
	0x85, 0x83, 0x09, 0x2B, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0x84, 0x09, 0x2C, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0x85, 0x09, 0x2D, 0x95, 0x02, 0xB1, 0x02,
	0x85, 0xA0, 0x09, 0x2E, 0x95, 0x01, 0xB1, 0x02,
	0x85, 0xE0, 0x09, 0x2F, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0xF0, 0x09, 0x30, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0xF1, 0x09, 0x31, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0xF2, 0x09, 0x32, 0x95, 0x34, 0xB1, 0x02,
	0x85, 0xF4, 0x09, 0x35, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0xF5, 0x09, 0x36, 0x95, 0x03, 0xB1, 0x02,
	0x85, 0x60, 0x09, 0x41, 0x95, 0x3F, 0xB1, 0x02,
	0x85, 0x61, 0x09, 0x42, 0xB1, 0x02,
	0x85, 0x62, 0x09, 0x43, 0xB1, 0x02,
	0x85, 0x63, 0x09, 0x44, 0xB1, 0x02,
	0x85, 0x64, 0x09, 0x45, 0xB1, 0x02,
	0x85, 0x65, 0x09, 0x46, 0xB1, 0x02,
	0x85, 0x68, 0x09, 0x47, 0xB1, 0x02,
	0x85, 0x70, 0x09, 0x48, 0xB1, 0x02,
	0x85, 0x71, 0x09, 0x49, 0xB1, 0x02,
	0x85, 0x72, 0x09, 0x4A, 0xB1, 0x02,
	0x85, 0x73, 0x09, 0x4B, 0xB1, 0x02,
	0x85, 0x74, 0x09, 0x4C, 0xB1, 0x02,
	0x85, 0x75, 0x09, 0x4D, 0xB1, 0x02,
	0x85, 0x76, 0x09, 0x4E, 0xB1, 0x02,
	0x85, 0x77, 0x09, 0x4F, 0xB1, 0x02,
	0x85, 0x78, 0x09, 0x50, 0xB1, 0x02,
	0x85, 0x79, 0x09, 0x51, 0xB1, 0x02,
	0x85, 0x7A, 0x09, 0x52, 0xB1, 0x02,
	0x85, 0x7B, 0x09, 0x53, 0xB1, 0x02,
	0xC0,
}

var defaultDescriptor = usb.Descriptor{
	Device: usb.DeviceDescriptor{
		BcdUSB:             0x0200,
		BDeviceClass:       0x00,
		BDeviceSubClass:    0x00,
		BDeviceProtocol:    0x00,
		BMaxPacketSize0:    0x40,
		IDVendor:           DefaultVID,
		IDProduct:          DefaultPID,
		BcdDevice:          0x0100,
		IManufacturer:      0x01,
		IProduct:           0x02,
		ISerialNumber:      0x00,
		BNumConfigurations: 0x01,
		Speed:              2,
	},
	Interfaces: []usb.InterfaceConfig{{
		Descriptor: usb.InterfaceDescriptor{
			BInterfaceNumber:   0x00,
			BAlternateSetting:  0x00,
			BNumEndpoints:      0x02,
			BInterfaceClass:    0x03,
			BInterfaceSubClass: 0x00,
			BInterfaceProtocol: 0x00,
			IInterface:         0x00,
		},
		HID: &usb.HIDFunction{
			Descriptor: usb.HIDDescriptor{
				BcdHID:       0x0111,
				BCountryCode: 0x00,
				Descriptors:  []usb.HIDSubDescriptor{{Type: usb.ReportDescType}},
			},
			Report: hid.Report{Items: []hid.Item{
				hid.UsagePage{Page: hid.UsagePageGenericDesktop},
				hid.Usage{Usage: hid.UsageGamePad},
				hid.Collection{Kind: hid.CollectionApplication, Items: []hid.Item{
					hid.AnyItem{Type: hid.ItemTypeGlobal, Tag: 0x08, Data: hid.Data{ReportIDInput}},
					hid.UsagePage{Page: hid.UsagePageGenericDesktop},
					hid.Usage{Usage: hid.UsageX},
					hid.Usage{Usage: hid.UsageY},
					hid.Usage{Usage: hid.UsageZ},
					hid.Usage{Usage: hid.UsageRz},
					hid.LogicalMinimum{Min: 0},
					hid.LogicalMaximum{Max: 255},
					hid.ReportSize{Bits: 8},
					hid.ReportCount{Count: 4},
					hid.Input{Flags: hid.MainData | hid.MainVar | hid.MainAbs},

					hid.UsagePage{Page: hid.UsagePageGenericDesktop},
					// L2 / R2 analog triggers. Must be Rx (0x33) / Ry (0x34) — the
					// usages a real DualSense uses — NOT Z (0x32) / Rz (0x35), which
					// duplicate the right-stick usages above. Duplicate usages in one
					// report confuse Windows' RawGameController axis enumeration, which
					// makes Xbox Game Bar (and other WGI RawGameController consumers)
					// mis-map the triggers — observed as "LT navigates the tab but RT
					// doesn't" + double-input. Steam is unaffected (reads raw HID).
					hid.Usage{Usage: 0x33}, // Rx = L2
					hid.Usage{Usage: 0x34}, // Ry = R2
					hid.LogicalMinimum{Min: 0},
					hid.LogicalMaximum{Max: 255},
					hid.ReportSize{Bits: 8},
					hid.ReportCount{Count: 2},
					hid.Input{Flags: hid.MainData | hid.MainVar | hid.MainAbs},

					hid.UsagePage{Page: 0xFF00},
					hid.Usage{Usage: 0x20},
					hid.ReportSize{Bits: 8},
					hid.ReportCount{Count: 1},
					hid.Input{Flags: hid.MainData | hid.MainVar | hid.MainAbs},

					hid.UsagePage{Page: hid.UsagePageGenericDesktop},
					hid.Usage{Usage: 0x39},
					hid.LogicalMinimum{Min: 0},
					hid.LogicalMaximum{Max: 7},
					hid.AnyItem{Type: hid.ItemTypeGlobal, Tag: 0x3, Data: hid.Data{0x00}},
					hid.AnyItem{Type: hid.ItemTypeGlobal, Tag: 0x4, Data: hid.Data{0x3B, 0x01}},
					hid.AnyItem{Type: hid.ItemTypeGlobal, Tag: 0x6, Data: hid.Data{0x14}},
					hid.ReportSize{Bits: 4},
					hid.ReportCount{Count: 1},
					hid.Input{Flags: hid.MainData | hid.MainVar | hid.MainAbs | hid.MainNullState},
					hid.AnyItem{Type: hid.ItemTypeGlobal, Tag: 0x6, Data: hid.Data{0x00}},

					hid.UsagePage{Page: hid.UsagePageButton},
					hid.UsageMinimum{Min: 0x01},
					hid.UsageMaximum{Max: 0x0E},
					hid.LogicalMinimum{Min: 0},
					hid.LogicalMaximum{Max: 1},
					hid.ReportCount{Count: 14},
					hid.ReportSize{Bits: 1},
					hid.Input{Flags: hid.MainData | hid.MainVar | hid.MainAbs},

					hid.UsagePage{Page: 0xFF00},
					hid.Usage{Usage: 0x20},
					hid.ReportSize{Bits: 6},
					hid.ReportCount{Count: 1},
					hid.Input{Flags: hid.MainData | hid.MainVar | hid.MainAbs},

					hid.UsagePage{Page: 0xFF00},
					hid.Usage{Usage: 0x20},
					hid.LogicalMinimum{Min: 0},
					hid.LogicalMaximum{Max: 255},
					hid.ReportSize{Bits: 8},
					hid.ReportCount{Count: 53},
					hid.Input{Flags: hid.MainData | hid.MainVar | hid.MainAbs},

					hid.AnyItem{Type: hid.ItemTypeGlobal, Tag: 0x08, Data: hid.Data{ReportIDOutput}},
					hid.UsagePage{Page: 0xFF00},
					hid.Usage{Usage: 0x21},
					hid.LogicalMinimum{Min: 0},
					hid.LogicalMaximum{Max: 255},
					hid.ReportSize{Bits: 8},
					hid.ReportCount{Count: 63},
					hid.Output{Flags: hid.MainData | hid.MainVar | hid.MainAbs},
				}},
			}},
		},
		Endpoints: []usb.EndpointDescriptor{
			{BEndpointAddress: EndpointIn, BMAttributes: 0x03, WMaxPacketSize: 64, BInterval: 4},
			{BEndpointAddress: EndpointOut, BMAttributes: 0x03, WMaxPacketSize: 64, BInterval: 4},
		},
	}},
	Strings: map[uint8]string{
		0: "\x04\x09",
		1: "Sony Interactive Entertainment",
		2: "Wireless Controller",
	},
}

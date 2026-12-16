package dualsensefull

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"

	"github.com/Alia5/VIIPER/apiclient"
	"github.com/Alia5/VIIPER/device"
	"github.com/Alia5/VIIPER/device/dualsense"
	"github.com/Alia5/VIIPER/internal/server/api"
	"github.com/Alia5/VIIPER/usb"
)

var TypeName = apiclient.DeviceType[CreateOptions]{
	Name: "dualsense_full",
}

var TypeNameEdge = apiclient.DeviceType[CreateOptions]{
	Name: "dualsenseedge_full",
}

func init() {
	api.RegisterDevice(TypeName.Name, &handler{edge: false})
	api.RegisterDevice(TypeNameEdge.Name, &handler{edge: true})
}

type handler struct {
	edge bool
}

func (h *handler) CreateDevice(ctx context.Context, o *device.CreateOptions) (usb.Device, error) {
	if h.edge {
		return NewEdge(ctx, o)
	}
	return New(ctx, o)
}

func (h *handler) StreamHandler() api.StreamHandlerFunc {
	return func(conn net.Conn, devPtr *usb.Device, logger *slog.Logger) error {
		if devPtr == nil || *devPtr == nil {
			return fmt.Errorf("nil device")
		}
		d, ok := (*devPtr).(*Device)
		if !ok {
			if h.edge {
				return fmt.Errorf("device is not dualsenseedge_full")
			}
			return fmt.Errorf("device is not dualsense_full")
		}

		d.SetOutputCallback(func(output OutputState) {
			data, err := output.MarshalBinary()
			if err != nil {
				logger.Error("failed to marshal feedback", "error", err)
				return
			}
			if _, err := conn.Write(data); err != nil {
				logger.Error("failed to send feedback", "error", err)
			}
		})

		buf := make([]byte, dualsense.InputStateSize)
		for {
			_, err := io.ReadFull(conn, buf)
			if err == io.EOF {
				logger.Info("client disconnected")
				return nil
			}
			if err != nil {
				return fmt.Errorf("read input state: %w", err)
			}
			var state dualsense.InputState
			if err := state.UnmarshalBinary(buf); err != nil {
				return fmt.Errorf("unmarshal input state: %w", err)
			}
			d.UpdateInputState(&state)
		}
	}
}

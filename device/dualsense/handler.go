package dualsense

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"

	"github.com/Alia5/VIIPER/apiclient"
	"github.com/Alia5/VIIPER/device"
	"github.com/Alia5/VIIPER/internal/server/api"
	"github.com/Alia5/VIIPER/usb"
)

var (
	TypeName     = apiclient.DeviceType[MetaState]{Name: "dualsense"}
	TypeNameEdge = apiclient.DeviceType[MetaState]{Name: "dualsenseedge"}
)

func init() {
	api.RegisterDevice(TypeName.Name, &handler{edge: false})
	api.RegisterDevice(TypeNameEdge.Name, &handler{edge: true})
}

type handler struct {
	edge bool
}

func (h *handler) CreateDevice(_ context.Context, o *device.CreateOptions) (usb.Device, error) {
	if h.edge {
		return NewEdge(o)
	}
	return New(o)
}

func (h *handler) StreamHandler() api.StreamHandlerFunc {
	return func(conn net.Conn, devPtr *usb.Device, logger *slog.Logger) error {
		if devPtr == nil || *devPtr == nil {
			return fmt.Errorf("nil device")
		}
		ds, ok := (*devPtr).(*DualSense)
		if !ok {
			return fmt.Errorf("device is not dualsense")
		}

		ds.SetOutputCallback(func(feedback OutputState) {
			data, err := feedback.MarshalBinary()
			if err != nil {
				logger.Error("failed to marshal feedback", "error", err)
				return
			}
			if _, err := conn.Write(data); err != nil {
				logger.Error("failed to send feedback", "error", err)
			}
		})

		buf := make([]byte, 33)
		for {
			if _, err := io.ReadFull(conn, buf); err != nil {
				if err == io.EOF {
					logger.Info("client disconnected")
					return nil
				}
				return fmt.Errorf("read input state: %w", err)
			}

			var state InputState
			if err := state.UnmarshalBinary(buf); err != nil {
				return fmt.Errorf("unmarshal input state: %w", err)
			}
			ds.UpdateInputState(&state)
		}
	}
}

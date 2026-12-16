package apiclient

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Alia5/VIIPER/apitypes"
	"github.com/Alia5/VIIPER/device"
)

// DeviceType binds a device type name to its strongly-typed DeviceSpecific creation options.
type DeviceType[T any] struct {
	Name string
}

// NoOptions is used for device types that have no DeviceSpecific creation options.
type NoOptions struct{}

// CreateOptions holds strongly-typed device creation options for the Go client.
type CreateOptions[T any] struct {
	IdVendor       *uint16
	IdProduct      *uint16
	DeviceSpecific *T
}

// DeviceAddTyped adds a new device using a strongly-typed DeviceType and CreateOptions.
func DeviceAddTyped[T any](c *Client, busID uint32, devType DeviceType[T], o *CreateOptions[T]) (*apitypes.Device, error) {
	return DeviceAddTypedCtx(context.Background(), c, busID, devType, o)
}

// DeviceAddTypedCtx is the context-aware version of DeviceAddTyped.
func DeviceAddTypedCtx[T any](ctx context.Context, c *Client, busID uint32, devType DeviceType[T], o *CreateOptions[T]) (*apitypes.Device, error) {
	var rawOpts *device.CreateOptions
	if o != nil {
		rawOpts = &device.CreateOptions{
			IdVendor:  o.IdVendor,
			IdProduct: o.IdProduct,
		}
		if o.DeviceSpecific != nil {
			b, err := json.Marshal(o.DeviceSpecific)
			if err != nil {
				return nil, fmt.Errorf("marshal CreateOptions.DeviceSpecific: %w", err)
			}
			var m map[string]any
			if err := json.Unmarshal(b, &m); err != nil {
				return nil, fmt.Errorf("invalid CreateOptions.DeviceSpecific JSON: %w", err)
			}
			rawOpts.DeviceSpecific = m
		}
	}
	return c.DeviceAddCtx(ctx, busID, devType.Name, rawOpts)
}

// AddDeviceAndConnectTyped creates a device using strongly-typed options and opens its stream.
func AddDeviceAndConnectTyped[T any](ctx context.Context, c *Client, busID uint32, devType DeviceType[T], o *CreateOptions[T]) (*DeviceStream, *apitypes.Device, error) {
	resp, err := DeviceAddTypedCtx(ctx, c, busID, devType, o)
	if err != nil {
		return nil, nil, err
	}
	stream, err := c.OpenStream(ctx, busID, resp.DevId)
	if err != nil {
		return nil, resp, err
	}
	return stream, resp, nil
}

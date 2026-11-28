//go:build !darwin && !windows && !linux

package desktop

import "context"

func listWindows(context.Context) ([]Rect, error) { return nil, ErrUnsupported }

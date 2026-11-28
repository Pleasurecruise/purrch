//go:build darwin

package platform

import (
	"context"
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/permissionflow"
)

func prepare() { mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory) }

func inputGroupNeeded() bool { return false }

// PetPanel makes the pet window a nonactivating panel: clicking or dragging
// the cat leaves the user's app in front, and the cat floats over every app
// and full-screen Space.
const PetPanel = true

// FixInput walks the user to Input Monitoring and waits for it.
func FixInput(ctx context.Context) error {
	if _, err := permissionflow.Request(ctx, permissionflow.InputMonitoring); err != nil {
		return err
	}
	_, err := permissionflow.Guide(ctx, permissionflow.InputMonitoring, permissionflow.GuideOptions{})
	return err
}

type nsRect struct{ X, Y, W, H float64 }

var unconstrainOnce sync.Once

func unconstrain() {
	unconstrainOnce.Do(func() {
		c := objc.GetClass("MyGoPanel")
		if c == 0 {
			return
		}
		c.AddMethod(objc.RegisterName("constrainFrameRect:toScreen:"),
			objc.NewIMP(func(_ objc.ID, _ objc.SEL, frame nsRect, _ objc.ID) nsRect { return frame }),
			"{CGRect={CGPoint=dd}{CGSize=dd}}@:{CGRect={CGPoint=dd}{CGSize=dd}}@")
	})
}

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

// FixInput opens Input Monitoring with the app to drag into the list.
func FixInput(ctx context.Context) error {
	if _, err := permissionflow.Guide(ctx, permissionflow.InputMonitoring, permissionflow.GuideOptions{}); err != nil {
		_, err = permissionflow.Request(ctx, permissionflow.InputMonitoring)
		return err
	}
	return nil
}

// InputGranted reports whether Input Monitoring is on.
func InputGranted() bool {
	st, err := permissionflow.Check(permissionflow.InputMonitoring)
	return err == nil && st == permissionflow.Granted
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

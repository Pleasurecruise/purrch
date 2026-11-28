package style

// The poses of a layered style.
const (
	PoseIdle          PoseID = "idle"
	PosePressLeft     PoseID = "press-left"
	PosePressRight    PoseID = "press-right"
	PoseScroll        PoseID = "scroll-unroll"
	PoseJumpStart     PoseID = "jump-start"
	PoseJumping       PoseID = "jump-ing"
	PoseStretchStart  PoseID = "stretch-start"
	PoseStretchHold   PoseID = "stretch-pose-default"
	PoseStretchActive PoseID = "stretch-pose-ing"
	PoseStretchEnd    PoseID = "stretch-end"
)

// PoseIDs lists every pose a layered style must have.
var PoseIDs = []PoseID{
	PoseIdle, PosePressLeft, PosePressRight, PoseScroll, PoseJumpStart,
	PoseJumping, PoseStretchStart, PoseStretchHold, PoseStretchActive, PoseStretchEnd,
}

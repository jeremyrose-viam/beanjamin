package coffee

import (
	"context"
	"errors"
	"testing"

	"go.viam.com/rdk/testutils/inject"
)

func clawsSwitchWithPoses(names ...string) *inject.Switch {
	sw := inject.NewSwitch("claws")
	sw.GetNumberOfPositionsFunc = func(context.Context, map[string]interface{}) (uint32, []string, error) {
		return uint32(len(names)), names, nil
	}
	return sw
}

func stepPoses(t *testing.T, steps []Step) []string {
	t.Helper()
	out := make([]string, len(steps))
	for i, st := range steps {
		if st.LinearConstraint == nil {
			t.Errorf("fridge move to %q is not a straight line", st.PoseName)
		}
		out[i] = st.PoseName
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestMilkGrabLifted(t *testing.T) {
	s := &beanjaminCoffee{settledScene: &sceneState{}, cfg: &Config{},
		clawsSw: clawsSwitchWithPoses("milk_left_grab", "milk_left_grab_lifted", "milk_right_grab")}
	if got, err := s.milkGrabLifted(context.Background(), "left"); err != nil || got != "milk_left_grab_lifted" {
		t.Errorf("milkGrabLifted(left) = %q, %v; want milk_left_grab_lifted", got, err)
	}
	if got, err := s.milkGrabLifted(context.Background(), "right"); err != nil || got != "" {
		t.Errorf("milkGrabLifted(right) = %q, %v; want \"\" (no lifted pose configured)", got, err)
	}
}

func TestMilkGrabLiftedSwitchError(t *testing.T) {
	sw := inject.NewSwitch("claws")
	sw.GetNumberOfPositionsFunc = func(context.Context, map[string]interface{}) (uint32, []string, error) {
		return 0, nil, errors.New("boom")
	}
	s := &beanjaminCoffee{settledScene: &sceneState{}, cfg: &Config{}, clawsSw: sw}
	if _, err := s.milkGrabLifted(context.Background(), "left"); err == nil {
		t.Fatal("expected the switch error to surface")
	}
}

func TestMilkReachAndLeaveStepsWithoutLiftedPose(t *testing.T) {
	s := &beanjaminCoffee{settledScene: &sceneState{}, cfg: &Config{}}
	if got, want := stepPoses(t, s.milkReachSteps("left", "")), []string{"milk_left_grab"}; !equalStrings(got, want) {
		t.Errorf("reach = %v, want %v", got, want)
	}
	if got, want := stepPoses(t, s.milkLeaveSteps("left", "")), []string{"milk_left_approach"}; !equalStrings(got, want) {
		t.Errorf("leave = %v, want %v", got, want)
	}
}

func TestMilkReachAndLeaveStepsWithLiftedPose(t *testing.T) {
	s := &beanjaminCoffee{settledScene: &sceneState{}, cfg: &Config{}}
	lifted := milkGrabLiftedPose("left")
	if got, want := stepPoses(t, s.milkReachSteps("left", lifted)), []string{lifted, "milk_left_grab"}; !equalStrings(got, want) {
		t.Errorf("reach = %v, want %v (in over the neck, then straight down)", got, want)
	}
	if got, want := stepPoses(t, s.milkLeaveSteps("left", lifted)), []string{lifted, "milk_left_approach"}; !equalStrings(got, want) {
		t.Errorf("leave = %v, want %v (straight up, then out)", got, want)
	}
}

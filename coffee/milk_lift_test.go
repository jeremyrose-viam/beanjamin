package coffee

import (
	"slices"
	"testing"
)

// A claws switch without milk_<spot>_grab_lifted must keep today's moves:
// straight in to the grab, and straight back out to the approach.
func TestMilkReachAndLeaveStepsWithoutLiftedPose(t *testing.T) {
	s := &beanjaminCoffee{settledScene: &sceneState{}, cfg: &Config{}}
	for name, tc := range map[string]struct {
		steps []Step
		want  []string
	}{
		"reach": {s.milkReachSteps("left", ""), []string{"milk_left_grab"}},
		"leave": {s.milkLeaveSteps("left", ""), []string{"milk_left_approach"}},
	} {
		var got []string
		for _, st := range tc.steps {
			if st.LinearConstraint == nil {
				t.Errorf("%s: move to %q is not a straight line", name, st.PoseName)
			}
			got = append(got, st.PoseName)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s = %v, want %v", name, got, tc.want)
		}
	}
}

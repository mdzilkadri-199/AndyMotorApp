package model

import "testing"

func TestServiceOrderStatusTransitions(t *testing.T) {
	cases := []struct {
		from, to ServiceOrderStatus
		want     bool
	}{
		{ServiceOrderPending, ServiceOrderInProgress, true},
		{ServiceOrderPending, ServiceOrderCancelled, true},
		{ServiceOrderPending, ServiceOrderCompleted, false},
		{ServiceOrderInProgress, ServiceOrderCompleted, true},
		{ServiceOrderInProgress, ServiceOrderCancelled, true},
		{ServiceOrderInProgress, ServiceOrderPending, false},
		{ServiceOrderCompleted, ServiceOrderCancelled, false},
		{ServiceOrderCompleted, ServiceOrderInProgress, false},
		{ServiceOrderCancelled, ServiceOrderInProgress, false},
	}
	for _, c := range cases {
		if got := c.from.CanTransitionTo(c.to); got != c.want {
			t.Errorf("%s -> %s = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestServiceOrderStatusEditable(t *testing.T) {
	if !ServiceOrderPending.Editable() || !ServiceOrderInProgress.Editable() {
		t.Error("pending dan in_progress harus bisa diedit")
	}
	if ServiceOrderCompleted.Editable() || ServiceOrderCancelled.Editable() {
		t.Error("completed dan cancelled tidak boleh diedit")
	}
}

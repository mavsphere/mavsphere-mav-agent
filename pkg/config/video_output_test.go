package config

import "testing"

func TestVideoOutputValidation(t *testing.T) {
	ok := []*VideoOutput{nil, {}, {Width: 320, Height: 240, Fps: 15, BitrateBps: 150_000, KeyframeMs: 2000}}
	for _, o := range ok {
		if err := o.validate(); err != nil {
			t.Fatal(err)
		}
	}
	bad := []*VideoOutput{{Width: 320}, {Width: 100, Height: 100}, {Fps: 60}, {BitrateBps: 150}, {KeyframeMs: 5}}
	for _, o := range bad {
		if o.validate() == nil {
			t.Fatalf("accepted %+v", *o)
		}
	}
}

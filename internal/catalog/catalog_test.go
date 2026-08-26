package catalog_test

import (
	"testing"

	"ebm-0d/internal/catalog"
)

func TestDefaultBodiesPass(t *testing.T) {
	bodies := catalog.DefaultBodies()
	if err := catalog.ValidateScaling(bodies); err != nil {
		t.Fatal(err)
	}
	rep, err := catalog.RunSuite(bodies)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK() {
		t.Fatalf("suite failed: passed=%d failed=%d", rep.Passed, rep.Failed)
	}
}

func TestEarthInExpectedBand(t *testing.T) {
	ref := catalog.DefaultBodies()[0]
	residuals, err := catalog.Evaluate(ref)
	if err != nil {
		t.Fatal(err)
	}
	if len(residuals) != 0 {
		t.Fatalf("earth out of band: %+v", residuals)
	}
}

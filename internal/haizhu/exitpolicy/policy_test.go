package exitpolicy

import (
	"testing"

	"github.com/Lee-xeo/Claude-Cage/internal/haizhu/store"
)

func TestEvaluatePolicyGate(t *testing.T) {
	pol := store.DefaultExitPolicy()

	resCN := Evaluate(&store.GeoInfo{IP: "203.0.113.1", CountryCode: "CN", CountryName: "China"}, pol)
	if resCN.State != StateBlock {
		t.Errorf("expected CN blocked, got %+v", resCN)
	}

	resPriv := Evaluate(&store.GeoInfo{IP: "192.168.1.5", CountryCode: "US"}, pol)
	if resPriv.State != StateBlock {
		t.Errorf("expected private IP blocked, got %+v", resPriv)
	}

	resUSRes := Evaluate(&store.GeoInfo{IP: "198.51.100.2", CountryCode: "US", City: "San Jose", ISP: "Comcast Cable"}, pol)
	if resUSRes.State != StatePass || resUSRes.IPType != "residential" {
		t.Errorf("expected US residential pass, got %+v", resUSRes)
	}

	resUSDC := Evaluate(&store.GeoInfo{IP: "198.51.100.3", CountryCode: "US", ISP: "DigitalOcean, LLC"}, pol)
	if resUSDC.State != StateWarn || resUSDC.IPType != "datacenter" {
		t.Errorf("expected datacenter warn, got %+v", resUSDC)
	}

	pol.AllowedCountries = []string{"JP"}
	resAllow := Evaluate(&store.GeoInfo{IP: "198.51.100.2", CountryCode: "US", ISP: "Comcast Cable"}, pol)
	if resAllow.State != StateBlock {
		t.Errorf("expected US blocked when allowlist=[JP], got %+v", resAllow)
	}
}

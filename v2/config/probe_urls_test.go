package config

import (
	"github.com/sagernet/sing-box/option"
	"testing"
)

func TestProbeFallbackURLsSurviveUnresolvablePrimary(t *testing.T) {
	opts := DefaultSdmOptions()
	opts.ConnectionTestUrl = "http://unresolvable.invalid/generate_204"
	opts.ConnectionTestUrls = nil
	if err := setExperimental(new(option.Options), opts); err != nil {
		t.Fatal(err)
	}
	if len(opts.ConnectionTestUrls) < 2 || opts.ConnectionTestUrls[0] != opts.ConnectionTestUrl {
		t.Fatal("backup endpoints removed before proxy could resolve primary")
	}
}

func TestExplicitProbeURLsArePreserved(t *testing.T) {
	opts := DefaultSdmOptions()
	opts.ConnectionTestUrls = []string{"http://custom.invalid/probe"}
	if err := setExperimental(new(option.Options), opts); err != nil {
		t.Fatal(err)
	}
	if len(opts.ConnectionTestUrls) != 1 || opts.ConnectionTestUrls[0] != "http://custom.invalid/probe" {
		t.Fatal("explicit endpoint configuration changed")
	}
}

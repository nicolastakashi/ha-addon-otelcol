package main

import "testing"

// Reads the real add-on files: fails if config.yaml or ci_options.json stop parsing.
func TestOptionSets(t *testing.T) {
	sets, err := optionSets("../../otelcol")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"all-http": "http", "all-grpc": "grpc", "defaults": "http", "http-path": "http"}
	if len(sets) != len(want) {
		t.Fatalf("got %d sets, want %d", len(sets), len(want))
	}
	for _, s := range sets {
		if s.options["otlp_protocol"] != want[s.name] {
			t.Errorf("%s: otlp_protocol = %v, want %s", s.name, s.options["otlp_protocol"], want[s.name])
		}
		if s.options["otlp_endpoint"] == "" || s.options["otlp_endpoint"] == nil {
			t.Errorf("%s: otlp_endpoint is empty (run.sh exits before validating)", s.name)
		}
	}
	if sets[2].options["logs_parse"] != false {
		t.Errorf("defaults: logs_parse = %v, want the config.yaml default false", sets[2].options["logs_parse"])
	}
}

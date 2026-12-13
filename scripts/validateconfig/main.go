// Command validateconfig checks that the add-on image starts with the config it ships:
// for each option set it runs the image's run.sh with OTELCOL_VALIDATE=1, which composes
// the config fragments and runs `otelcol-ha validate` (decode, Validate, build every
// component; nothing is started).
//
// Option sets: every feature on (otelcol/tests/ci_options.json) with each exporter, the
// defaults from otelcol/config.yaml, and http with an endpoint that has a path and no port.
//
//	go run ./validateconfig -image otelcol-ci -platform linux/amd64 -addon ../otelcol
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

func main() {
	image := flag.String("image", "otelcol-ci", "image to validate")
	platform := flag.String("platform", "linux/amd64", "image platform (QEMU for foreign arches)")
	addon := flag.String("addon", "../otelcol", "add-on directory (config.yaml, tests/ci_options.json)")
	flag.Parse()

	sets, err := optionSets(*addon)
	if err != nil {
		fail(err)
	}
	dir, err := os.MkdirTemp("", "options")
	if err != nil {
		fail(err)
	}
	defer os.RemoveAll(dir)

	for _, s := range sets {
		path := filepath.Join(dir, s.name+".json")
		raw, _ := json.Marshal(s.options)
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			fail(err)
		}
		fmt.Printf("::group::%s\n", s.name)
		cmd := exec.Command("docker", "run", "--rm", "--platform", *platform,
			"-e", "OTELCOL_VALIDATE=1",
			"-e", "SUPERVISOR_TOKEN=ci", // health_sensors is only on with a token
			"-v", path+":/data/options.json:ro", *image)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		err := cmd.Run()
		fmt.Println("::endgroup::")
		if err != nil {
			fail(fmt.Errorf("%s: %w", s.name, err))
		}
	}
}

type optionSet struct {
	name    string
	options map[string]any
}

func optionSets(addon string) ([]optionSet, error) {
	all := map[string]any{}
	raw, err := os.ReadFile(filepath.Join(addon, "tests", "ci_options.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &all); err != nil {
		return nil, fmt.Errorf("ci_options.json: %w", err)
	}

	var cfg struct {
		Options map[string]any `yaml:"options"`
	}
	raw, err = os.ReadFile(filepath.Join(addon, "config.yaml"))
	if err != nil {
		return nil, err
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("config.yaml: %w", err)
	}
	defaults := cfg.Options
	defaults["otlp_endpoint"] = all["otlp_endpoint"] // the only required option, empty by default

	http, grpc := maps.Clone(all), maps.Clone(all)
	http["otlp_protocol"], grpc["otlp_protocol"] = "http", "grpc"
	// OTLP/HTTP base URL with a path and no port (Dynatrace /api/v2/otlp, Grafana Cloud /otlp):
	// valid for http, but not for the gRPC exporter, which must then not be configured at all.
	httpPath := maps.Clone(http)
	httpPath["otlp_endpoint"] = "https://otlp.invalid/api/v2/otlp"
	return []optionSet{{"all-http", http}, {"all-grpc", grpc}, {"defaults", defaults}, {"http-path", httpPath}}, nil
}

func fail(err error) {
	fmt.Printf("::error::%v\n", err)
	os.Exit(1)
}

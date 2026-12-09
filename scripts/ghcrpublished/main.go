// Command ghcrpublished tells whether an image tag is already on GHCR, so CI never
// overwrites a published version. It writes push=true (tag missing) or push=false (tag
// present) to $GITHUB_OUTPUT and fails on any other registry answer.
//
//	GITHUB_ACTOR=... GITHUB_TOKEN=... go run ./ghcrpublished <owner>/<image> <tag>
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

const registry = "https://ghcr.io"

// Single-arch and multi-arch manifests, OCI and Docker.
const accept = "application/vnd.oci.image.index.v1+json, application/vnd.oci.image.manifest.v1+json, " +
	"application/vnd.docker.distribution.manifest.v2+json, application/vnd.docker.distribution.manifest.list.v2+json"

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: ghcrpublished <owner>/<image> <tag>")
		os.Exit(2)
	}
	repo, tag := os.Args[1], os.Args[2]
	client := &http.Client{Timeout: 30 * time.Second}
	published, err := exists(client, registry, repo, tag, os.Getenv("GITHUB_ACTOR"), os.Getenv("GITHUB_TOKEN"))
	if err != nil {
		fmt.Printf("::error::ghcr.io/%s:%s lookup failed: %v\n", repo, tag, err)
		os.Exit(1)
	}
	if published {
		fmt.Printf("::notice::ghcr.io/%s:%s is already published; bump version in otelcol/config.yaml to release.\n", repo, tag)
	}
	if err := output("push", fmt.Sprint(!published)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// exists is true on 200, false on 404 and an error on anything else (auth, 5xx, rate
// limit): when in doubt, do not publish.
func exists(c *http.Client, base, repo, tag, user, pass string) (bool, error) {
	req, _ := http.NewRequest(http.MethodGet, base+"/token?scope="+url.QueryEscape("repository:"+repo+":pull"), nil)
	if pass != "" {
		req.SetBasicAuth(user, pass)
	}
	resp, err := c.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("token: HTTP %d", resp.StatusCode)
	}
	var tok struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tok); err != nil || tok.Token == "" {
		return false, fmt.Errorf("token: no token in response (%v)", err)
	}

	req, _ = http.NewRequest(http.MethodHead, base+"/v2/"+repo+"/manifests/"+url.PathEscape(tag), nil)
	req.Header.Set("Authorization", "Bearer "+tok.Token)
	req.Header.Set("Accept", accept)
	resp, err = c.Do(req)
	if err != nil {
		return false, err
	}
	resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	default:
		return false, fmt.Errorf("manifest: HTTP %d", resp.StatusCode)
	}
}

// output appends key=value to $GITHUB_OUTPUT (stdout when run outside Actions).
func output(key, value string) error {
	path := os.Getenv("GITHUB_OUTPUT")
	if path == "" {
		fmt.Printf("%s=%s\n", key, value)
		return nil
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "%s=%s\n", key, value)
	return err
}

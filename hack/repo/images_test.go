// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

//go:build images

package repo

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type descriptor struct {
	MediaType string
	Digest    string
	Platform  struct{ OS, Architecture string }
}

type manifest struct {
	Config      descriptor
	Manifests   []descriptor
	Layers      []descriptor
	Annotations map[string]string
}

func readJSON(t *testing.T, file string, into any) {
	t.Helper()
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(src, into); err != nil {
		t.Fatalf("%s: %v", file, err)
	}
}

func TestImages(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	settings, err := os.ReadFile(filepath.Join(root, ".ko.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	base := regexp.MustCompile(`(?m)^defaultBaseImage: \S+@(sha256:[0-9a-f]{64})$`).FindSubmatch(settings)
	if base == nil {
		t.Fatal(".ko.yaml does not pin defaultBaseImage by digest")
	}
	for _, name := range []string{"anakind", "anakin-agent"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			layout := filepath.Join(root, "dist", "images", name)
			blob := func(digest string) string {
				return filepath.Join(layout, "blobs", strings.Replace(digest, ":", "/", 1))
			}
			var index manifest
			readJSON(t, filepath.Join(layout, "index.json"), &index)
			if len(index.Manifests) != 1 {
				t.Fatalf("E3: the layout has %d images, want 1", len(index.Manifests))
			}
			var platforms manifest
			readJSON(t, blob(index.Manifests[0].Digest), &platforms)
			if name := platforms.Annotations["org.opencontainers.image.base.name"]; !strings.HasSuffix(name, "@"+string(base[1])) {
				t.Errorf("E3: the base image is %q, .ko.yaml pins %s", name, base[1])
			}
			var got []string
			for _, d := range platforms.Manifests {
				got = append(got, d.Platform.OS+"/"+d.Platform.Architecture)
				checkImage(t, name, d, blob)
			}
			slices.Sort(got)
			if want := []string{"linux/amd64", "linux/arm64"}; !slices.Equal(got, want) {
				t.Errorf("E3: got platforms %q, want %q", got, want)
			}
		})
	}
}

func checkImage(t *testing.T, name string, d descriptor, blob func(string) string) {
	t.Helper()
	var image manifest
	readJSON(t, blob(d.Digest), &image)
	var config struct {
		Created string
		Config  struct {
			User   string
			Labels map[string]string
		}
	}
	readJSON(t, blob(image.Config.Digest), &config)
	if !regexp.MustCompile(`^[1-9]\d*(:\d+)?$`).MatchString(config.Config.User) {
		t.Errorf("E3: the image runs as user %q, want a numeric user that is not root", config.Config.User)
	}
	for key, value := range config.Config.Labels {
		if regexp.MustCompile(`\d{4}-\d{2}-\d{2}T`).MatchString(value) {
			t.Errorf("label %s holds the time %s", key, value)
		}
	}
	artifact := name + "-linux-" + d.Platform.Architecture
	want, err := os.ReadFile(filepath.Join(repoRoot(t), "dist", artifact))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(binaryInImage(t, name, image.Layers, blob), want) {
		t.Errorf("the binary in the image differs from dist/%s", artifact)
	}
}

func binaryInImage(t *testing.T, name string, layers []descriptor, blob func(string) string) []byte {
	t.Helper()
	for _, layer := range layers {
		file, err := os.Open(blob(layer.Digest))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = file.Close() })
		unzipped, err := gzip.NewReader(file)
		if err != nil {
			t.Fatal(err)
		}
		files := tar.NewReader(unzipped)
		for {
			header, err := files.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if path.Clean("/"+header.Name) != "/ko-app/"+name || header.Typeflag != tar.TypeReg {
				continue
			}
			src, err := io.ReadAll(files)
			if err != nil {
				t.Fatal(err)
			}
			return src
		}
	}
	t.Fatalf("no layer has /ko-app/%s", name)
	return nil
}

func TestSBOMs(t *testing.T) {
	t.Parallel()
	subjects := artifactNames()
	for _, name := range []string{"anakind", "anakin-agent"} {
		subjects = append(subjects, name+"-image-linux-amd64", name+"-image-linux-arm64")
	}
	for _, subject := range subjects {
		t.Run(subject, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(repoRoot(t), "dist", "sbom")
			var spdx struct{ SPDXVersion string }
			readJSON(t, filepath.Join(dir, subject+".spdx.json"), &spdx)
			if !strings.HasPrefix(spdx.SPDXVersion, "SPDX-2.") {
				t.Errorf("E4: SPDX version is %q", spdx.SPDXVersion)
			}
			var cyclonedx struct{ BOMFormat, SpecVersion string }
			readJSON(t, filepath.Join(dir, subject+".cdx.json"), &cyclonedx)
			if cyclonedx.BOMFormat != "CycloneDX" || cyclonedx.SpecVersion == "" {
				t.Errorf("E4: CycloneDX header is %+v", cyclonedx)
			}
		})
	}
}

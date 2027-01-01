// SPDX-FileCopyrightText: Boyan Balev and contributors
// SPDX-License-Identifier: Elastic-2.0

package repo

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	mitLicence = `MIT License

Copyright (c) 2026 Example

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
`
	iscLicence = `ISC License

Copyright (c) 2026 Example

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES WITH
REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY
AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY SPECIAL, DIRECT,
INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES WHATSOEVER RESULTING FROM
LOSS OF USE, DATA OR PROFITS, WHETHER IN AN ACTION OF CONTRACT, NEGLIGENCE OR
OTHER TORTIOUS ACTION, ARISING OUT OF OR IN CONNECTION WITH THE USE OR
PERFORMANCE OF THIS SOFTWARE.
`
	gplNotice = `
This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU General Public License for more details.

You should have received a copy of the GNU General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/>.
`
)

func TestLicenceCheck(t *testing.T) {
	t.Parallel()
	const askUs = "All rights reserved. Ask us.\n"
	only := func(text string) map[string]string { return map[string]string{"LICENSE": text} }
	tests := []struct {
		name  string
		allow string
		leaf  map[string]string
		file  string
		want  []string
	}{
		{"allowed", "MIT\n", only(mitLicence), "main.go", nil},
		{"two allowed", "MIT\nISC\n", only(iscLicence), "main.go", nil},
		{"two files allowed", "MIT\nISC\n", map[string]string{"LICENSE": mitLicence, "LICENSE-ISC": iscLicence}, "main.go", nil},
		{"B4 unlisted", "MIT\n", only(iscLicence), "main.go", []string{"leaf/LICENSE", "ISC"}},
		{"B4 unlisted on windows only", "MIT\n", only(iscLicence), "main_windows.go", []string{"leaf/LICENSE", "ISC"}},
		{"B4 unlisted on arm64 only", "MIT\n", only(iscLicence), "main_arm64.go", []string{"leaf/LICENSE", "ISC"}},
		{"B4 GPL notice below an allowed text", "MIT\n", only(mitLicence + gplNotice), "main.go", []string{"leaf/LICENSE", "GPL-3.0"}},
		{"B4 unknown", "MIT\n", only(askUs), "main.go", []string{"leaf/LICENSE", "unknown"}},
		{"B4 missing", "MIT\n", nil, "main.go", []string{"example.com/leaf has no licence file"}},
		{"B4 empty allowlist", "", only(mitLicence), "main.go", []string{"licences.allow"}},
		{
			"B4 unlisted LICENSE behind an allowed COPYING", "MIT\n",
			map[string]string{"COPYING": mitLicence, "LICENSE": iscLicence},
			"main.go",
			[]string{"leaf/LICENSE", "ISC"},
		},
		{
			"B4 unlisted second file on windows only", "MIT\n",
			map[string]string{"LICENSE": mitLicence, "LICENSE.ISC": iscLicence},
			"main_windows.go",
			[]string{"leaf/LICENSE.ISC", "ISC"},
		},
		{
			"B4 unknown second file", "MIT\n",
			map[string]string{"LICENSE": mitLicence, "LICENSE-EXTRA": askUs},
			"main.go",
			[]string{"leaf/LICENSE-EXTRA"},
		},
		{
			"B4 unlisted in the module root above an allowed package", "MIT\n",
			map[string]string{
				"LICENSE": iscLicence, "leaf.go": "package leaf\n", "sub/sub.go": "package sub\n", "sub/LICENSE": mitLicence,
				"../middle/middle.go": "package middle\n\nimport _ \"example.com/leaf/sub\"\n",
			},
			"main.go",
			[]string{"leaf/LICENSE", "ISC"},
		},
		{
			"B4 unlisted second file beside a package", "MIT\n",
			map[string]string{
				"LICENSE": mitLicence, "leaf.go": "package leaf\n\nimport _ \"example.com/leaf/sub\"\n",
				"sub/sub.go": "package sub\n", "sub/LICENSE": mitLicence, "sub/licence-isc.txt": iscLicence,
			},
			"main.go",
			[]string{"leaf/sub/licence-isc.txt", "ISC"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := copyRepo(t)
			write := func(path, src string) {
				t.Helper()
				writeFile(t, filepath.Join(dir, path), src)
			}
			write("licences.allow", tt.allow)
			write("fixture/go.mod", "module "+module+"/fixture\n\ngo 1.27.0\n\n"+
				"require example.com/middle v1.0.0\n\nrequire example.com/leaf v1.0.0 // indirect\n\n"+
				"replace example.com/middle => ./middle\n\nreplace example.com/leaf => ./leaf\n")
			write("fixture/main.go", "package main\n\nfunc main() {}\n")
			write("fixture/"+strings.Replace(tt.file, "main", "use", 1), "//go:build !dev\n\npackage main\n\nimport _ \"example.com/middle\"\n")
			write("fixture/middle/go.mod", "module example.com/middle\n\ngo 1.27.0\n\nrequire example.com/leaf v1.0.0\n")
			write("fixture/middle/LICENSE", mitLicence)
			write("fixture/middle/middle.go", "package middle\n\nimport _ \"example.com/leaf\"\n")
			write("fixture/leaf/go.mod", "module example.com/leaf\n\ngo 1.27.0\n")
			write("fixture/leaf/leaf.go", "package leaf\n")
			for path, src := range tt.leaf {
				write("fixture/leaf/"+path, src)
			}
			out, ok := runMake(t, dir, []string{"GOFLAGS=-tags=dev", "CDPATH=."}, "check-licences", "GO_MODULES=fixture")
			if tt.want == nil {
				if !ok {
					t.Errorf("allowed licences were refused:\n%s", out)
				}
				return
			}
			requireRefusal(t, out, ok, tt.want...)
		})
	}
}

func TestLicenceListsAgree(t *testing.T) {
	t.Parallel()
	allow, err := os.ReadFile(filepath.Join(repoRoot(t), "licences.allow"))
	if err != nil {
		t.Fatal(err)
	}
	deny, err := os.ReadFile(filepath.Join(repoRoot(t), "deny.toml"))
	if err != nil {
		t.Fatal(err)
	}
	block := regexp.MustCompile(`(?ms)^\[licenses\]$.*?^allow = \[(.*?)\]`).FindSubmatch(deny)
	if block == nil {
		t.Fatal("deny.toml has no allow list in [licenses]")
	}
	want := strings.Fields(string(allow))
	var got []string
	for _, m := range regexp.MustCompile(`"([^"]+)"`).FindAllSubmatch(block[1], -1) {
		got = append(got, string(m[1]))
	}
	slices.Sort(want)
	slices.Sort(got)
	if len(want) == 0 || !slices.Equal(got, want) {
		t.Errorf("deny.toml allows %q, licences.allow allows %q", got, want)
	}
	copyleft := regexp.MustCompile(`GPL|MPL|EPL|CDDL|EUPL|OSL|SSPL`)
	for _, name := range want {
		if copyleft.MatchString(name) {
			t.Errorf("licences.allow has the copyleft licence %s", name)
		}
	}
}

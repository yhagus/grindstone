//go:build ignore

// Command check-pins fails when two files disagree about the version of the
// same tool, or when a Compose file or a test chooses an image version of its
// own. It reads the project in the directory given as argument, and neither
// uses the network nor looks at the tools installed on this machine.
package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// dependencies is the only file that chooses the images of PostgreSQL, Redis
// and RustFS.
const dependencies = "deploy/compose/dependencies.yaml"

// rehearsal is the old PostgreSQL release that upgrades are rehearsed from.
const rehearsal = "postgres:16"

// pin is a place that records or repeats a version. The first group of
// pattern matches the version.
type pin struct {
	file    string
	part    string // which of several places in file, if there are more
	pattern string
}

func (p pin) String() string {
	if p.part == "" {
		return p.file
	}
	return p.file + " (" + p.part + ")"
}

// tools lists every version that more than one file holds. The first pin is
// the one to change; the others follow it.
var tools = []struct {
	name string
	pins []pin
}{
	{"Go", []pin{
		{file: "go.mod", pattern: `(?m)^go ([\d.]+)$`},
		{file: "Dockerfile", pattern: `(?m)^FROM golang:([\d.]+)`},
	}},
	{"protoc-gen-go", []pin{
		{file: "go.mod", pattern: `google\.golang\.org/protobuf v([\d.]+)`},
		{file: "buf.gen.yaml", pattern: `/protoc-gen-go@v([\d.]+)`},
	}},
	// The generator is released from commits, so only its base version counts.
	{"protoc-gen-go-http", []pin{
		{file: "go.mod", pattern: `github\.com/go-kratos/kratos/v3 v([\d.]+)`},
		{file: "buf.gen.yaml", pattern: `/protoc-gen-go-http/v3@v([\d.]+)`},
	}},
	{"Node.js", []pin{
		{file: "web/.nvmrc", pattern: `^([\d.]+)\s*$`},
		{file: "web/package.json", part: "engines", pattern: `"node": "([\d.]+)"`},
		{file: "web/Dockerfile", pattern: `(?m)^FROM node:([\d.]+)`},
	}},
	{"pnpm", []pin{
		{file: "web/package.json", part: "packageManager", pattern: `"packageManager": "pnpm@([\d.]+)`},
		{file: "web/package.json", part: "engines", pattern: `"pnpm": "([\d.]+)"`},
		{file: "web/README.md", pattern: `pnpm@([\d.]+)`},
	}},
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: check-pins <project directory>")
		os.Exit(2)
	}
	findings, err := check(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "check-pins:", err)
		os.Exit(2)
	}
	if len(findings) > 0 {
		fmt.Println("Pinned versions that disagree:")
		for _, finding := range findings {
			fmt.Println(finding)
		}
		os.Exit(1)
	}
}

func check(root string) ([]string, error) {
	findings, err := checkTools(root)
	if err != nil {
		return nil, err
	}
	images, err := checkImages(root)
	return append(findings, images...), err
}

func checkTools(root string) ([]string, error) {
	var findings []string
	for _, tool := range tools {
		var want string
		for i, p := range tool.pins {
			body, err := os.ReadFile(filepath.Join(root, p.file))
			if err != nil {
				return nil, err
			}
			match := regexp.MustCompile(p.pattern).FindSubmatch(body)
			switch {
			case match == nil:
				findings = append(findings, fmt.Sprintf("%s has no %s version", p, tool.name))
			case i == 0:
				want = string(match[1])
			case want != "" && string(match[1]) != want:
				findings = append(findings, fmt.Sprintf("%s has %s %s, but %s pins %s", p, tool.name, match[1], tool.pins[0], want))
			}
		}
	}
	return findings, nil
}

// checkImages reports the images that another file than dependencies pins
// although that file has them, and those that a test pins although a Compose
// file has them.
func checkImages(root string) ([]string, error) {
	recorded, err := composeImages(filepath.Join(root, dependencies))
	if err != nil {
		return nil, err
	}
	if len(recorded) == 0 {
		return nil, errors.New(dependencies + " pins no image")
	}
	owners := map[string]string{} // image name without its tag -> file
	for _, image := range recorded {
		owners[repository(image)] = dependencies
	}

	var files []string
	for _, pattern := range []string{"compose*.yaml", "deploy/compose/compose*.yaml"} {
		found, err := filepath.Glob(filepath.Join(root, pattern))
		if err != nil {
			return nil, err
		}
		files = append(files, found...)
	}
	var findings []string
	for _, file := range files {
		images, err := composeImages(file)
		if err != nil {
			return nil, err
		}
		for _, image := range images {
			if owner, ok := owners[repository(image)]; !ok {
				owners[repository(image)] = filepath.Base(file)
			} else if owner == dependencies && !isRehearsal(image) {
				findings = append(findings, fmt.Sprintf("%s pins %s: extend the service in %s instead", filepath.Base(file), image, owner))
			}
		}
	}

	err = filepath.WalkDir(filepath.Join(root, "tests"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		literals, err := stringLiterals(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		for _, text := range literals {
			owner, ok := owners[repository(text)]
			if ok && text != repository(text) && !isRehearsal(text) {
				findings = append(findings, fmt.Sprintf("%s pins %s: use support.Image, which reads %s", filepath.ToSlash(name), text, owner))
			}
		}
		return nil
	})
	return findings, err
}

func isRehearsal(image string) bool {
	return image == rehearsal || strings.HasPrefix(image, rehearsal+"-") || strings.HasPrefix(image, rehearsal+".")
}

// repository returns an image without its tag and digest.
func repository(image string) string {
	image, _, _ = strings.Cut(image, "@")
	if colon := strings.LastIndex(image, ":"); colon > strings.LastIndex(image, "/") {
		return image[:colon]
	}
	return image
}

func composeImages(file string) ([]string, error) {
	body, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var project struct {
		Services map[string]struct{ Image string }
	}
	if err := yaml.Unmarshal(body, &project); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	var images []string
	for _, service := range project.Services {
		if service.Image != "" {
			images = append(images, service.Image)
		}
	}
	return images, nil
}

func stringLiterals(file string) ([]string, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var literals []string
	ast.Inspect(parsed, func(node ast.Node) bool {
		if literal, ok := node.(*ast.BasicLit); ok && literal.Kind == token.STRING {
			if text, err := strconv.Unquote(literal.Value); err == nil {
				literals = append(literals, text)
			}
		}
		return true
	})
	return literals, nil
}

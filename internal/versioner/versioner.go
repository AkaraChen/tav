package versioner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	toml "github.com/pelletier/go-toml"

	"github.com/akarachen/tav/internal/semver"
)

var packageVersionPattern = regexp.MustCompile(`("version"\s*:\s*)"(?:\\.|[^"\\])*"`)

var cargoVersionPaths = [][]string{
	{"package", "version"},
	{"workspace", "package", "version"},
	{"version"},
}

type Paths struct {
	PackageJSON string
	CargoTOML   string
	TauriConf   string
}

type Skip struct {
	Path   string
	Reason string
}

type Result struct {
	OldVersion string
	NewVersion string
	Updated    []string
	Skipped    []Skip
}

type packageState struct {
	Exists     bool
	HasVersion bool
	Version    string
}

type cargoState struct {
	Exists   bool
	Versions map[string]string
}

type tauriState struct {
	Versions map[string]string
	HasPkg   bool
}

func ResolvePaths(baseDir, packagePath, cargoPath, tauriPath string) (Paths, error) {
	tauriConf := tauriPath
	if tauriConf == "" {
		srcTauri := filepath.Join(baseDir, "src-tauri", "tauri.conf.json")
		if fileExists(srcTauri) {
			tauriConf = srcTauri
		} else {
			tauriConf = filepath.Join(baseDir, "tauri.conf.json")
		}
	} else {
		tauriConf = resolvePath(baseDir, tauriConf)
	}

	if !fileExists(tauriConf) {
		return Paths{}, fmt.Errorf("tauri config not found: %s", tauriConf)
	}

	if packagePath == "" {
		packagePath = filepath.Join(baseDir, "package.json")
	} else {
		packagePath = resolvePath(baseDir, packagePath)
	}

	if cargoPath == "" {
		cargoPath = filepath.Join(filepath.Dir(tauriConf), "Cargo.toml")
	} else {
		cargoPath = resolvePath(baseDir, cargoPath)
	}

	return Paths{
		PackageJSON: packagePath,
		CargoTOML:   cargoPath,
		TauriConf:   tauriConf,
	}, nil
}

func BumpProject(paths Paths, kind string) (Result, error) {
	pkgState, err := readPackageJSON(paths.PackageJSON)
	if err != nil {
		return Result{}, err
	}

	cargoState, err := readCargoTOML(paths.CargoTOML)
	if err != nil {
		return Result{}, err
	}

	tauriState, err := readTauriConfig(paths.TauriConf)
	if err != nil {
		return Result{}, err
	}

	versions := map[string][]string{}
	addVersion := func(origin, version string) {
		versions[version] = append(versions[version], origin)
	}

	if pkgState.HasVersion {
		addVersion(paths.PackageJSON, pkgState.Version)
	}

	for key, version := range cargoState.Versions {
		addVersion(fmt.Sprintf("%s:%s", paths.CargoTOML, key), version)
	}

	for key, version := range tauriState.Versions {
		addVersion(fmt.Sprintf("%s:%s", paths.TauriConf, key), version)
	}

	if len(versions) == 0 {
		return Result{}, errors.New("no version field found in package.json, Cargo.toml, or tauri.conf.json")
	}

	if len(versions) > 1 {
		return Result{}, fmt.Errorf("version mismatch across files: %s", formatVersionMismatch(versions))
	}

	var oldVersion string
	for version := range versions {
		oldVersion = version
	}

	newVersion, err := semver.Bump(oldVersion, kind)
	if err != nil {
		return Result{}, err
	}

	result := Result{
		OldVersion: oldVersion,
		NewVersion: newVersion,
	}

	if pkgState.Exists {
		if pkgState.HasVersion {
			if err := updatePackageJSON(paths.PackageJSON, newVersion); err != nil {
				return Result{}, err
			}
			result.Updated = append(result.Updated, paths.PackageJSON)
		} else {
			result.Skipped = append(result.Skipped, Skip{Path: paths.PackageJSON, Reason: "no version field"})
		}
	} else {
		result.Skipped = append(result.Skipped, Skip{Path: paths.PackageJSON, Reason: "file not found"})
	}

	if cargoState.Exists {
		if len(cargoState.Versions) > 0 {
			if err := updateCargoTOML(paths.CargoTOML, newVersion); err != nil {
				return Result{}, err
			}
			result.Updated = append(result.Updated, paths.CargoTOML)
		} else {
			result.Skipped = append(result.Skipped, Skip{Path: paths.CargoTOML, Reason: "no version field"})
		}
	} else {
		result.Skipped = append(result.Skipped, Skip{Path: paths.CargoTOML, Reason: "file not found"})
	}

	if err := updateTauriConfig(paths.TauriConf, newVersion); err != nil {
		return Result{}, err
	}
	result.Updated = append(result.Updated, paths.TauriConf)

	return result, nil
}

func readPackageJSON(path string) (packageState, error) {
	if !fileExists(path) {
		return packageState{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return packageState{}, fmt.Errorf("read package.json: %w", err)
	}

	var doc map[string]json.RawMessage
	if err := json.Unmarshal(data, &doc); err != nil {
		return packageState{}, fmt.Errorf("parse package.json: %w", err)
	}

	raw, ok := doc["version"]
	if !ok {
		return packageState{Exists: true}, nil
	}

	var version string
	if err := json.Unmarshal(raw, &version); err != nil {
		return packageState{}, fmt.Errorf("package.json version must be a string")
	}

	return packageState{
		Exists:     true,
		HasVersion: true,
		Version:    version,
	}, nil
}

func updatePackageJSON(path, newVersion string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read package.json: %w", err)
	}

	loc := packageVersionPattern.FindSubmatchIndex(data)
	if loc == nil {
		return fmt.Errorf("package.json version field not found")
	}

	quotedVersion, err := json.Marshal(newVersion)
	if err != nil {
		return fmt.Errorf("encode package.json version: %w", err)
	}

	updated := make([]byte, 0, len(data)-((loc[1]-loc[0])-(loc[3]-loc[2]))+len(quotedVersion))
	updated = append(updated, data[:loc[0]]...)
	updated = append(updated, data[loc[2]:loc[3]]...)
	updated = append(updated, quotedVersion...)
	updated = append(updated, data[loc[1]:]...)

	if err := os.WriteFile(path, updated, 0o644); err != nil {
		return fmt.Errorf("write package.json: %w", err)
	}

	return nil
}

func readCargoTOML(path string) (cargoState, error) {
	if !fileExists(path) {
		return cargoState{}, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return cargoState{}, fmt.Errorf("read Cargo.toml: %w", err)
	}

	tree, err := toml.LoadBytes(data)
	if err != nil {
		return cargoState{}, fmt.Errorf("parse Cargo.toml: %w", err)
	}

	versions := map[string]string{}
	for _, pathParts := range cargoVersionPaths {
		if !tree.HasPath(pathParts) {
			continue
		}

		value := tree.GetPath(pathParts)
		version, ok := value.(string)
		if !ok {
			return cargoState{}, fmt.Errorf("Cargo.toml %s must be a string", strings.Join(pathParts, "."))
		}
		versions[strings.Join(pathParts, ".")] = version
	}

	return cargoState{
		Exists:   true,
		Versions: versions,
	}, nil
}

func updateCargoTOML(path, newVersion string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read Cargo.toml: %w", err)
	}

	tree, err := toml.LoadBytes(data)
	if err != nil {
		return fmt.Errorf("parse Cargo.toml: %w", err)
	}

	lines := splitLines(string(data))
	for _, pathParts := range cargoVersionPaths {
		if !tree.HasPath(pathParts) {
			continue
		}

		position := tree.GetPositionPath(pathParts)
		if position.Line <= 0 || position.Line > len(lines) {
			return fmt.Errorf("invalid Cargo.toml position for %s", strings.Join(pathParts, "."))
		}

		replaced, err := replaceQuotedAssignmentValue(lines[position.Line-1], newVersion)
		if err != nil {
			return fmt.Errorf("update Cargo.toml %s: %w", strings.Join(pathParts, "."), err)
		}
		lines[position.Line-1] = replaced
	}

	if err := os.WriteFile(path, []byte(strings.Join(lines, "")), 0o644); err != nil {
		return fmt.Errorf("write Cargo.toml: %w", err)
	}

	return nil
}

func readTauriConfig(path string) (tauriState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return tauriState{}, fmt.Errorf("read tauri.conf.json: %w", err)
	}

	root, err := decodeJSONObject(data)
	if err != nil {
		return tauriState{}, fmt.Errorf("parse tauri.conf.json: %w", err)
	}

	state := tauriState{
		Versions: map[string]string{},
	}

	if raw, ok := root["version"]; ok {
		version, ok := raw.(string)
		if !ok {
			return tauriState{}, errors.New("tauri.conf.json version must be a string")
		}
		state.Versions["version"] = version
	}

	if rawPkg, ok := root["package"]; ok {
		state.HasPkg = true
		pkg, ok := rawPkg.(map[string]any)
		if !ok {
			return tauriState{}, errors.New("tauri.conf.json package must be an object")
		}
		if rawVersion, ok := pkg["version"]; ok {
			version, ok := rawVersion.(string)
			if !ok {
				return tauriState{}, errors.New("tauri.conf.json package.version must be a string")
			}
			state.Versions["package.version"] = version
		}
	}

	return state, nil
}

func updateTauriConfig(path, newVersion string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read tauri.conf.json: %w", err)
	}

	root, err := decodeJSONObject(data)
	if err != nil {
		return fmt.Errorf("parse tauri.conf.json: %w", err)
	}

	_, hasTopLevelVersion := root["version"]

	rawPkg, hasPackage := root["package"]
	var pkg map[string]any
	if hasPackage {
		var ok bool
		pkg, ok = rawPkg.(map[string]any)
		if !ok {
			return errors.New("tauri.conf.json package must be an object")
		}
	}

	_, hasPackageVersion := pkg["version"]

	if hasTopLevelVersion {
		root["version"] = newVersion
	}

	if hasPackageVersion {
		pkg["version"] = newVersion
		root["package"] = pkg
	}

	if !hasTopLevelVersion && !hasPackageVersion {
		if hasPackage {
			pkg["version"] = newVersion
			root["package"] = pkg
		} else {
			root["version"] = newVersion
		}
	}

	if err := writeJSONObject(path, data, root); err != nil {
		return fmt.Errorf("write tauri.conf.json: %w", err)
	}

	return nil
}

func decodeJSONObject(data []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var root map[string]any
	if err := decoder.Decode(&root); err != nil {
		return nil, err
	}

	if root == nil {
		return nil, errors.New("expected JSON object")
	}

	return root, nil
}

func writeJSONObject(path string, original []byte, root map[string]any) error {
	indent := detectJSONIndent(original)
	lineEnding := detectLineEnding(original)
	if lineEnding == "" {
		lineEnding = "\n"
	}

	formatted, err := json.MarshalIndent(root, "", indent)
	if err != nil {
		return err
	}

	if lineEnding != "\n" {
		formatted = bytes.ReplaceAll(formatted, []byte("\n"), []byte(lineEnding))
	}

	if bytes.HasSuffix(original, []byte(lineEnding)) {
		formatted = append(formatted, []byte(lineEnding)...)
	}

	return os.WriteFile(path, formatted, 0o644)
}

func detectJSONIndent(data []byte) string {
	lines := strings.Split(string(data), "\n")
	for _, line := range lines[1:] {
		trimmed := strings.TrimLeft(line, " \t")
		if trimmed == "" {
			continue
		}

		prefix := line[:len(line)-len(trimmed)]
		if prefix != "" {
			return prefix
		}
	}

	return "  "
}

func detectLineEnding(data []byte) string {
	if bytes.Contains(data, []byte("\r\n")) {
		return "\r\n"
	}
	if bytes.Contains(data, []byte("\n")) {
		return "\n"
	}
	return ""
}

func replaceQuotedAssignmentValue(line, newValue string) (string, error) {
	eqIndex := strings.IndexByte(line, '=')
	if eqIndex == -1 {
		return "", errors.New("assignment not found")
	}

	valueIndex := eqIndex + 1
	for valueIndex < len(line) && (line[valueIndex] == ' ' || line[valueIndex] == '\t') {
		valueIndex++
	}

	if valueIndex >= len(line) {
		return "", errors.New("missing assignment value")
	}

	quote := line[valueIndex]
	if quote != '"' && quote != '\'' {
		return "", errors.New("version value must be a quoted string")
	}

	endIndex, err := findClosingQuote(line, valueIndex)
	if err != nil {
		return "", err
	}

	return line[:valueIndex] + string(quote) + newValue + string(quote) + line[endIndex+1:], nil
}

func findClosingQuote(line string, start int) (int, error) {
	quote := line[start]
	escaped := false

	for index := start + 1; index < len(line); index++ {
		switch line[index] {
		case '\\':
			if quote == '"' && !escaped {
				escaped = true
				continue
			}
		case quote:
			if !escaped {
				return index, nil
			}
		}

		escaped = false
	}

	return 0, errors.New("unterminated quoted string")
}

func splitLines(content string) []string {
	if content == "" {
		return []string{""}
	}

	lines := make([]string, 0, strings.Count(content, "\n")+1)
	start := 0
	for index := 0; index < len(content); index++ {
		if content[index] != '\n' {
			continue
		}
		lines = append(lines, content[start:index+1])
		start = index + 1
	}

	if start < len(content) {
		lines = append(lines, content[start:])
	}

	return lines
}

func formatVersionMismatch(versions map[string][]string) string {
	keys := make([]string, 0, len(versions))
	for version := range versions {
		keys = append(keys, version)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, version := range keys {
		origins := append([]string(nil), versions[version]...)
		sort.Strings(origins)
		parts = append(parts, fmt.Sprintf("%s in %s", version, strings.Join(origins, ", ")))
	}

	return strings.Join(parts, "; ")
}

func resolvePath(baseDir, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(baseDir, path)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// CoverageData holds the aggregated report data.
type CoverageData struct {
	Overall        float64        `json:"overall"`
	TotalFiles     int            `json:"totalFiles"`
	CoveredLines   int            `json:"coveredLines"`
	UncoveredLines int            `json:"uncoveredLines"`
	TestsRun       int            `json:"testsRun"`
	TestsPassed    int            `json:"testsPassed"`
	TestsFailed    int            `json:"testsFailed"`
	TestsSkipped   int            `json:"testsSkipped"`
	ExecutionTime  string         `json:"executionTime"`
	GoVersion      string         `json:"goVersion"`
	RaceDetection  string         `json:"raceDetection"`
	Files          []FileInfo     `json:"files"`
	Timestamp      string         `json:"timestamp"`
	PackageStats   []PackageStats `json:"packageStats"`
	BuildInfo      BuildInfo      `json:"buildInfo"`
	CoverageMode   string         `json:"coverageMode"`
	TrendData      *TrendData     `json:"trendData,omitempty"`
}

// FileInfo holds data for a single source file.
type FileInfo struct {
	Name                 string     `json:"name"`
	Package              string     `json:"package"`
	Coverage             float64    `json:"coverage"`
	Covered              int        `json:"covered"`
	Uncovered            int        `json:"uncovered"`
	Lines                []LineInfo `json:"lines"`
	Functions            int        `json:"functions"`
	Complexity           int        `json:"complexity"`
	CyclomaticComplexity int        `json:"cyclomaticComplexity"`
	RelPath              string     `json:"relPath"`
	FullPath             string     `json:"fullPath"`
	FileSize             int64      `json:"fileSize"`
	LastModified         string     `json:"lastModified"`
	TestFileExists       bool       `json:"testFileExists"`
}

// LineInfo holds data for a single line of code.
type LineInfo struct {
	Number       int    `json:"number"`
	Content      string `json:"content"`
	Count        int    `json:"count"`
	Function     string `json:"function,omitempty"`
	LineStatus   string `json:"lineStatus"`
	IsExecutable bool   `json:"isExecutable"`
}

// PackageStats holds aggregated data for a single package.
type PackageStats struct {
	Name         string  `json:"name"`
	Files        int     `json:"files"`
	Coverage     float64 `json:"coverage"`
	Covered      int     `json:"covered"`
	Uncovered    int     `json:"uncovered"`
	TestFiles    int     `json:"testFiles"`
	Complexity   int     `json:"complexity"`
	LastModified string  `json:"lastModified"`
}

// BuildInfo holds information about the Go build environment.
type BuildInfo struct {
	GOOS       string            `json:"goos"`
	GOARCH     string            `json:"goarch"`
	GoRoot     string            `json:"goroot"`
	GoPath     string            `json:"gopath"`
	CGOEnabled bool              `json:"cgoEnabled"`
	BuildTags  []string          `json:"buildTags"`
	Env        map[string]string `json:"env"`
}

// TestResults holds summary of test execution.
type TestResults struct {
	TestsRun       int
	TestsPassed    int
	TestsFailed    int
	TestsSkipped   int
	Duration       string
	Benchmarks     int
	Examples       int
	Output         string
	PackageResults map[string]PackageTestResult
}

// PackageTestResult holds results for a single test package.
type PackageTestResult struct {
	Package  string
	Status   string
	Duration string
	Coverage float64
}

// TrendData holds historical coverage data.
type TrendData struct {
	PreviousCoverage float64        `json:"previousCoverage"`
	Trend            string         `json:"trend"` // up, down, stable
	TrendPercentage  float64        `json:"trendPercentage"`
	History          []HistoryPoint `json:"history"`
}

// HistoryPoint represents a single point in the coverage history trend.
type HistoryPoint struct {
	Timestamp string  `json:"timestamp"`
	Coverage  float64 `json:"coverage"`
}

// Config holds command-line configuration.
type Config struct {
	Verbose      bool
	RaceEnabled  bool
	BuildTags    []string
	ExcludeFiles []string
	CoverMode    string
	Parallel     int
}

func main() {
	fmt.Println("🧪 Generating Enhanced Test Coverage Report...")

	config := parseFlags()

	if err := setupDirectories(); err != nil {
		log.Fatalf("Failed to setup directories: %v", err)
	}

	fmt.Println("📊 Running tests with coverage...")
	testResults, err := runTestsWithCoverage(config)
	if err != nil {
		log.Fatalf("Failed to run tests: %v", err)
	}

	fmt.Println("📋 Parsing coverage profile...")
	coverageData, err := parseCoverageProfile("test/coverage/coverage.out", testResults)
	if err != nil {
		log.Fatalf("Failed to parse coverage profile: %v", err)
	}

	loadTrendData(coverageData)

	fmt.Println("🎨 Generating reports...")
	var wg sync.WaitGroup
	errChan := make(chan error, 4)

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := generateHTMLReport(coverageData); err != nil {
			errChan <- fmt.Errorf("HTML report: %v", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := generateFileReports(coverageData); err != nil {
			errChan <- fmt.Errorf("file reports: %v", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := generateJSONReport(coverageData); err != nil {
			errChan <- fmt.Errorf("JSON report: %v", err)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		if err := generateCoverageBadge(coverageData); err != nil {
			errChan <- fmt.Errorf("badge generation: %v", err)
		}
	}()

	wg.Wait()
	close(errChan)

	for err := range errChan {
		log.Printf("Warning: %v", err)
	}

	saveTrendData(coverageData)

	printSummary(coverageData)
}

func parseFlags() *Config {
	return &Config{
		Verbose:     false,
		RaceEnabled: isCGOAvailable(),
		BuildTags:   []string{},
		CoverMode:   "atomic",
		Parallel:    4,
		ExcludeFiles: []string{
			"internal/core",
			"internal/docs",
			"internal/graphql/generated",
			"scripts",
			"pkg/utils",
		},
	}
}

func setupDirectories() error {
	dirs := []string{
		"test/coverage",
		"test/coverage/files",
		"test/coverage/badges",
		"test/coverage/history",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	return nil
}

func runTestsWithCoverage(config *Config) (*TestResults, error) {
	cgoEnabled := "0"
	if config.RaceEnabled && isCGOAvailable() {
		cgoEnabled = "1"
	}

	// Get all packages
	allPkgsCmd := exec.Command("go", "list", "./...")
	output, err := allPkgsCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list packages: %v", err)
	}
	allPkgs := strings.Split(strings.TrimSpace(string(output)), "\n")

	// Filter packages
	pkgsToTest := []string{}
	for _, pkg := range allPkgs {
		if pkg == "" {
			continue
		}
		exclude := false
		for _, excludedPkg := range config.ExcludeFiles {
			if strings.Contains(pkg, excludedPkg) {
				exclude = true
				break
			}
		}
		if !exclude {
			pkgsToTest = append(pkgsToTest, pkg)
		}
	}

	// Build test command
	args := []string{"test", "-v", "-coverprofile=test/coverage/coverage.out"}

	// Set cover mode
	args = append(args, fmt.Sprintf("-covermode=%s", config.CoverMode))

	// Add race detection if available
	if config.RaceEnabled && cgoEnabled == "1" {
		args = append(args, "-race")
	}

	// Add parallel flag
	if config.Parallel > 0 {
		args = append(args, fmt.Sprintf("-parallel=%d", config.Parallel))
	}

	// Add build tags
	if len(config.BuildTags) > 0 {
		args = append(args, "-tags", strings.Join(config.BuildTags, ","))
	}

	// Add packages to test
	if len(pkgsToTest) > 0 {
		args = append(args, pkgsToTest...)
	} else {
		args = append(args, "./...")
	}

	// Set environment from the parent process
	env := os.Environ()

	fmt.Printf("🔧 Running: go %s\n", strings.Join(args, " "))
	fmt.Printf("📦 Testing packages: %d\n", len(pkgsToTest))

	cmd := exec.Command("go", args...)
	cmd.Env = env
	testOutput, err := cmd.CombinedOutput()
	outputStr := string(testOutput)

	if config.Verbose {
		fmt.Println("📝 Test Output:")
		fmt.Println(outputStr)
	}

	results := parseTestResults(outputStr)
	results.Output = outputStr

	if err != nil && results.TestsFailed > 0 {
		fmt.Printf("⚠️ %d test(s) failed\n", results.TestsFailed)
	}

	return results, nil
}

func parseTestResults(output string) *TestResults {
	results := &TestResults{
		TestsRun:       0,
		TestsPassed:    0,
		TestsFailed:    0,
		TestsSkipped:   0,
		Duration:       "0s",
		Benchmarks:     0,
		Examples:       0,
		PackageResults: make(map[string]PackageTestResult),
	}

	lines := strings.Split(output, "\n")

	testRunRegex := regexp.MustCompile(`=== RUN\s+(.+)`)
	testPassRegex := regexp.MustCompile(`---\s+PASS:\s+(.+?)\s+\((.+?)\)`)
	testFailRegex := regexp.MustCompile(`---\s+FAIL:\s+(.+?)\s+\((.+?)\)`)
	testSkipRegex := regexp.MustCompile(`---\s+SKIP:\s+(.+?)\s+\((.+?)\)`)
	packageSummaryRegex := regexp.MustCompile(`^(ok|PASS)\s+(.+?)\s+([\d.]+s)\s+.*?(?:coverage:\s+([\d.]+)%\s+of\s+statements)?`)
	packageFailRegex := regexp.MustCompile(`^(FAIL)\s+(.+?)\s+([\d.]+s)?`)
	benchmarkRegex := regexp.MustCompile(`Benchmark\w+`)

	var totalDuration float64
	var testNames = make(map[string]bool)

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if matches := testRunRegex.FindStringSubmatch(line); matches != nil {
			testName := matches[1]
			if !testNames[testName] {
				testNames[testName] = true
				results.TestsRun++
			}
		}

		if matches := testPassRegex.FindStringSubmatch(line); matches != nil {
			results.TestsPassed++
			if duration, err := time.ParseDuration(matches[2]); err == nil {
				totalDuration += duration.Seconds()
			}
		}

		if matches := testFailRegex.FindStringSubmatch(line); matches != nil {
			results.TestsFailed++
			if duration, err := time.ParseDuration(matches[2]); err == nil {
				totalDuration += duration.Seconds()
			}
		}

		if matches := testSkipRegex.FindStringSubmatch(line); matches != nil {
			results.TestsSkipped++
		}

		if benchmarkRegex.MatchString(line) {
			results.Benchmarks++
		}

		if matches := packageSummaryRegex.FindStringSubmatch(line); matches != nil {
			packageName := matches[2]
			duration := matches[3]
			coverage := 0.0
			if len(matches) > 4 && matches[4] != "" {
				coverage, _ = strconv.ParseFloat(matches[4], 64)
			}

			results.PackageResults[packageName] = PackageTestResult{
				Package:  packageName,
				Status:   "PASS",
				Duration: duration,
				Coverage: coverage,
			}

			if dur, err := time.ParseDuration(duration); err == nil {
				totalDuration += dur.Seconds()
			}
		}

		if matches := packageFailRegex.FindStringSubmatch(line); matches != nil {
			packageName := matches[2]
			duration := ""
			if len(matches) > 3 && matches[3] != "" {
				duration = matches[3]
			}

			results.PackageResults[packageName] = PackageTestResult{
				Package:  packageName,
				Status:   "FAIL",
				Duration: duration,
				Coverage: 0,
			}
		}
	}

	if totalDuration > 0 {
		results.Duration = fmt.Sprintf("%.2fs", totalDuration)
	}

	if results.TestsRun < (results.TestsPassed + results.TestsFailed + results.TestsSkipped) {
		results.TestsRun = results.TestsPassed + results.TestsFailed + results.TestsSkipped
	}

	fmt.Printf("📊 Parsed Test Results: %d run, %d passed, %d failed, %d skipped, duration: %s\n",
		results.TestsRun, results.TestsPassed, results.TestsFailed, results.TestsSkipped, results.Duration)

	return results
}

func parseCoverageProfile(filePath string, testResults *TestResults) (*CoverageData, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("could not open coverage profile: %v", err)
	}
	defer file.Close()

	fileMap := make(map[string]*FileInfo)
	packageMap := make(map[string]*PackageStats)
	var totalCovered, totalUncovered int
	var coverageMode string

	scanner := bufio.NewScanner(file)
	lineRegex := regexp.MustCompile(`^(.+?):(\d+)\.(\d+),(\d+)\.(\d+)\s(\d+)\s(\d+)$`)

	// Read the mode line
	if scanner.Scan() {
		firstLine := scanner.Text()
		if strings.HasPrefix(firstLine, "mode:") {
			coverageMode = strings.TrimPrefix(firstLine, "mode: ")
		}
	}

	// Process each coverage line
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		matches := lineRegex.FindStringSubmatch(line)
		if len(matches) != 8 {
			continue
		}

		filename := matches[1]

		// Skip files we don't want to track
		if shouldSkipFile(filename) {
			continue
		}

		startLine, _ := strconv.Atoi(matches[2])
		// startCol := matches[3] - not needed for line-level coverage
		endLine, _ := strconv.Atoi(matches[4])
		// endCol := matches[5] - not needed for line-level coverage
		numStmts, _ := strconv.Atoi(matches[6])
		count, _ := strconv.Atoi(matches[7])

		// Skip if no statements to track
		if numStmts == 0 {
			continue
		}

		// Get absolute path
		absPath, err := filepath.Abs(filename)
		if err != nil {
			absPath = filename
		}

		// Initialize file info if it doesn't exist
		if _, exists := fileMap[filename]; !exists {
			packageName := extractPackageName(filename)
			fileInfo := &FileInfo{
				Name:       filepath.Base(filename),
				Package:    packageName,
				Coverage:   0,
				Covered:    0,
				Uncovered:  0,
				Lines:      []LineInfo{},
				Functions:  0,
				Complexity: 0,
				RelPath:    filename,
				FullPath:   absPath,
			}

			// Get file stats
			if info, err := os.Stat(absPath); err == nil {
				fileInfo.FileSize = info.Size()
				fileInfo.LastModified = info.ModTime().Format("2006-01-02 15:04:05")
			}

			fileInfo.TestFileExists = testFileExists(filename)
			fileMap[filename] = fileInfo

			// Initialize package stats
			if _, exists := packageMap[packageName]; !exists {
				packageMap[packageName] = &PackageStats{
					Name:      packageName,
					Files:     0,
					Coverage:  0,
					Covered:   0,
					Uncovered: 0,
				}
			}
		}

		// Add line coverage information for each line in the block
		for lineNum := startLine; lineNum <= endLine; lineNum++ {
			// Check if we already have this line (avoid duplicates)
			lineExists := false
			for i, existingLine := range fileMap[filename].Lines {
				if existingLine.Number == lineNum {
					// Update existing line with higher count if needed
					if count > existingLine.Count {
						fileMap[filename].Lines[i].Count = count
					}
					lineExists = true
					break
				}
			}

			if !lineExists {
				fileMap[filename].Lines = append(fileMap[filename].Lines, LineInfo{
					Number:       lineNum,
					Content:      "",
					Count:        count,
					IsExecutable: true,
				})
			}
		}

		// Aggregate coverage stats for this block
		if count > 0 {
			fileMap[filename].Covered += numStmts
			totalCovered += numStmts
		} else {
			fileMap[filename].Uncovered += numStmts
			totalUncovered += numStmts
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading coverage profile: %v", err)
	}

	// Process all files in parallel
	var wg sync.WaitGroup
	for _, fileInfo := range fileMap {
		wg.Add(1)
		go func(fi *FileInfo) {
			defer wg.Done()
			populateFileContent(fi)
			calculateEnhancedMetrics(fi)
		}(fileInfo)
	}
	wg.Wait()

	// Build final file list and calculate final coverage percentages
	var files []FileInfo
	var totalStatements int

	for _, fileInfo := range fileMap {
		total := fileInfo.Covered + fileInfo.Uncovered
		if total > 0 {
			fileInfo.Coverage = float64(fileInfo.Covered) / float64(total) * 100
		}
		files = append(files, *fileInfo)
		totalStatements += total

		// Update package stats
		pkg := packageMap[fileInfo.Package]
		pkg.Files++
		pkg.Covered += fileInfo.Covered
		pkg.Uncovered += fileInfo.Uncovered
		pkg.Complexity += fileInfo.Complexity

		if pkg.LastModified < fileInfo.LastModified {
			pkg.LastModified = fileInfo.LastModified
		}
	}

	// Calculate package coverage percentages
	var packageStats []PackageStats
	for _, pkg := range packageMap {
		total := pkg.Covered + pkg.Uncovered
		if total > 0 {
			pkg.Coverage = float64(pkg.Covered) / float64(total) * 100
		}
		packageStats = append(packageStats, *pkg)
	}

	// Sort files and packages by coverage (descending)
	sort.Slice(files, func(i, j int) bool {
		if files[i].Coverage == files[j].Coverage {
			return files[i].Name < files[j].Name
		}
		return files[i].Coverage > files[j].Coverage
	})

	sort.Slice(packageStats, func(i, j int) bool {
		if packageStats[i].Coverage == packageStats[j].Coverage {
			return packageStats[i].Name < packageStats[j].Name
		}
		return packageStats[i].Coverage > packageStats[j].Coverage
	})

	// Calculate overall coverage
	var overallCoverage float64
	if totalStatements > 0 {
		overallCoverage = float64(totalCovered) / float64(totalStatements) * 100
	}

	buildInfo := getBuildInfo()

	return &CoverageData{
		Overall:        overallCoverage,
		TotalFiles:     len(files),
		CoveredLines:   totalCovered,
		UncoveredLines: totalUncovered,
		TestsRun:       testResults.TestsRun,
		TestsPassed:    testResults.TestsPassed,
		TestsFailed:    testResults.TestsFailed,
		TestsSkipped:   testResults.TestsSkipped,
		ExecutionTime:  testResults.Duration,
		GoVersion:      getGoVersion(),
		RaceDetection:  getRaceDetectionStatus(),
		Files:          files,
		PackageStats:   packageStats,
		BuildInfo:      buildInfo,
		CoverageMode:   coverageMode,
		Timestamp:      time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func shouldSkipFile(filename string) bool {
	// Exclude Go test files, generated files, vendor directory, etc.
	skipPatterns := []struct {
		pattern   string
		matchType string
	}{
		{"_test.go", "suffix"},
		{".pb.go", "suffix"},
		{".gen.go", "suffix"},
		{"mock_", "contains"},
		{"vendor/", "contains"},
		{"docs/", "contains"},
		{"testdata/", "contains"},
		{"cmd/server/", "contains"},
	}

	// Normalize path separators for cross-platform compatibility
	normalizedFilename := filepath.ToSlash(filename)

	for _, skip := range skipPatterns {
		switch skip.matchType {
		case "suffix":
			if strings.HasSuffix(normalizedFilename, skip.pattern) {
				return true
			}
		case "contains":
			if strings.Contains(normalizedFilename, skip.pattern) {
				return true
			}
		case "prefix":
			if strings.HasPrefix(normalizedFilename, skip.pattern) {
				return true
			}
		}
	}
	return false
}

func testFileExists(sourceFile string) bool {
	dir := filepath.Dir(sourceFile)
	base := filepath.Base(sourceFile)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)

	testFile := filepath.Join(dir, name+"_test.go")
	_, err := os.Stat(testFile)
	return err == nil
}

func calculateEnhancedMetrics(fileInfo *FileInfo) {
	complexity := 0
	cyclomaticComplexity := 1
	functionCount := 0
	currentFunction := ""

	for i, line := range fileInfo.Lines {
		content := strings.TrimSpace(line.Content)

		funcRegex := regexp.MustCompile(`^func\s+(\w+)`)
		if matches := funcRegex.FindStringSubmatch(content); matches != nil {
			functionCount++
			currentFunction = matches[1]
			cyclomaticComplexity++
		}

		if currentFunction != "" && i < len(fileInfo.Lines) {
			fileInfo.Lines[i].Function = currentFunction
		}

		complexityIndicators := map[string]int{
			"if":     1,
			"else":   1,
			"for":    1,
			"range":  1,
			"switch": 1,
			"case":   1,
			"select": 1,
			"&&":     1,
			"||":     1,
			"defer":  1,
			"go":     1,
			"?":      1,
		}

		for indicator, weight := range complexityIndicators {
			count := strings.Count(content, indicator)
			complexity += count * weight
			if count > 0 {
				cyclomaticComplexity += count
			}
		}
	}

	fileInfo.Functions = functionCount
	fileInfo.Complexity = complexity
	fileInfo.CyclomaticComplexity = cyclomaticComplexity
}

func getBuildInfo() BuildInfo {
	buildInfo := BuildInfo{
		Env: make(map[string]string),
	}

	vars := []string{"GOOS", "GOARCH", "GOROOT", "GOPATH", "CGO_ENABLED"}
	for _, v := range vars {
		if output, err := exec.Command("go", "env", v).Output(); err == nil {
			value := strings.TrimSpace(string(output))
			buildInfo.Env[v] = value

			switch v {
			case "GOOS":
				buildInfo.GOOS = value
			case "GOARCH":
				buildInfo.GOARCH = value
			case "GOROOT":
				buildInfo.GoRoot = value
			case "GOPATH":
				buildInfo.GoPath = value
			case "CGO_ENABLED":
				buildInfo.CGOEnabled = value == "1"
			}
		}
	}

	return buildInfo
}

func getRaceDetectionStatus() string {
	if isCGOAvailable() {
		return "Enabled"
	}
	return "Disabled (CGO required)"
}

func loadTrendData(data *CoverageData) {
	historyFile := "test/coverage/history/trend.json"
	if content, err := os.ReadFile(historyFile); err == nil {
		var history []HistoryPoint
		if json.Unmarshal(content, &history) == nil {
			if len(history) > 0 {
				prev := history[len(history)-1]
				trend := &TrendData{
					PreviousCoverage: prev.Coverage,
					History:          history,
				}

				diff := data.Overall - prev.Coverage
				trend.TrendPercentage = diff

				if diff > 0.1 {
					trend.Trend = "up"
				} else if diff < -0.1 {
					trend.Trend = "down"
				} else {
					trend.Trend = "stable"
				}

				data.TrendData = trend
			}
		}
	}
}

func saveTrendData(data *CoverageData) {
	historyFile := "test/coverage/history/trend.json"

	var history []HistoryPoint
	if content, err := os.ReadFile(historyFile); err == nil {
		json.Unmarshal(content, &history)
	}

	history = append(history, HistoryPoint{
		Timestamp: data.Timestamp,
		Coverage:  data.Overall,
	})

	if len(history) > 100 {
		history = history[len(history)-100:]
	}

	if content, err := json.MarshalIndent(history, "", "  "); err == nil {
		os.WriteFile(historyFile, content, 0644)
	}
}

func generateCoverageBadge(data *CoverageData) error {
	color := "red"
	if data.Overall >= 90 {
		color = "brightgreen"
	} else if data.Overall >= 70 {
		color = "yellow"
	}

	badgeURL := fmt.Sprintf("https://img.shields.io/badge/coverage-%.1f%%--%s", data.Overall, color)

	badgeData := map[string]interface{}{
		"schemaVersion": 1,
		"label":         "coverage",
		"message":       fmt.Sprintf("%.1f%%", data.Overall),
		"color":         color,
		"namedLogo":     "go",
	}

	if content, err := json.MarshalIndent(badgeData, "", "  "); err == nil {
		return os.WriteFile("test/coverage/badges/badge.json", content, 0644)
	}

	return os.WriteFile("test/coverage/badges/badge.url", []byte(badgeURL), 0644)
}

func printSummary(data *CoverageData) {
	fmt.Printf("\n✅ Enhanced coverage report generated!\n")
	fmt.Printf("📊 Overall Coverage: %.1f%%", data.Overall)

	if data.TrendData != nil {
		switch data.TrendData.Trend {
		case "up":
			fmt.Printf(" ↗️ (+%.1f%%)", data.TrendData.TrendPercentage)
		case "down":
			fmt.Printf(" ↘️ (%.1f%%)", data.TrendData.TrendPercentage)
		case "stable":
			fmt.Printf(" ➡️ (stable)")
		}
	}
	fmt.Println()

	fmt.Printf("📁 Files Analyzed: %d\n", data.TotalFiles)
	fmt.Printf("📦 Packages: %d\n", len(data.PackageStats))
	fmt.Printf("🧪 Tests: %d run, %d passed, %d failed", data.TestsRun, data.TestsPassed, data.TestsFailed)
	if data.TestsSkipped > 0 {
		fmt.Printf(", %d skipped", data.TestsSkipped)
	}
	fmt.Println()
	fmt.Printf("⏱️  Execution Time: %s\n", data.ExecutionTime)
	fmt.Printf("🏗️  Build: %s/%s (%s)\n", data.BuildInfo.GOOS, data.BuildInfo.GOARCH, data.GoVersion)
	fmt.Printf("🏃 Race Detection: %s\n", data.RaceDetection)
	fmt.Printf("📄 Main Report: test/coverage/coverage.html\n")
	fmt.Printf("📊 JSON Data: test/coverage/coverage.json\n")
	fmt.Printf("🏷️  Badge: test/coverage/badges/badge.json\n")
	fmt.Printf("🔗 Open Report: file://%s\n", getAbsolutePath("test/coverage/coverage.html"))
}

func extractPackageName(filename string) string {
	cleanPath := filepath.Clean(filename)
	dir := filepath.Dir(cleanPath)
	parts := strings.Split(dir, string(filepath.Separator))

	for i := len(parts) - 1; i >= 0; i-- {
		part := parts[i]
		if part != "." && part != ".." && part != "" {
			if part == "mocks" && i > 0 {
				return parts[i-1] + "/mocks"
			}
			if part == "internal" && i < len(parts)-1 {
				return part + "/" + parts[i+1]
			}
			return part
		}
	}
	return "main"
}

func classifyLine(content string, lineInfo *LineInfo) string {
	trimmed := strings.TrimSpace(content)

	if trimmed == "" {
		return "not-tracked"
	}

	if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") || strings.HasSuffix(trimmed, "*/") {
		return "not-tracked"
	}

	if strings.HasPrefix(trimmed, "package ") {
		return "not-tracked"
	}

	if strings.HasPrefix(trimmed, "import") {
		return "not-tracked"
	}

	if strings.HasPrefix(trimmed, "type ") && !strings.Contains(trimmed, "=") {
		return "not-tracked"
	}

	if strings.HasPrefix(trimmed, "var ") && !strings.Contains(trimmed, "=") {
		return "not-tracked"
	}

	if trimmed == "{" || trimmed == "}" {
		return "not-tracked"
	}

	if trimmed == ")" {
		return "not-tracked"
	}

	if lineInfo != nil && lineInfo.IsExecutable {
		if lineInfo.Count > 0 {
			return "covered"
		}
		return "uncovered"
	}

	return "not-tracked"
}

func populateFileContent(fileInfo *FileInfo) {
	var content []byte
	var err error

	cwd, _ := os.Getwd()

	pathsToTry := []string{
		fileInfo.FullPath,
		fileInfo.RelPath,
		filepath.Join(cwd, fileInfo.RelPath),
		filepath.Clean(fileInfo.RelPath),
		strings.TrimPrefix(fileInfo.RelPath, "./"),
	}

	if !strings.HasPrefix(fileInfo.RelPath, "/") {
		pathsToTry = append(pathsToTry,
			filepath.Join(".", fileInfo.RelPath),
			filepath.Join("..", fileInfo.RelPath),
		)
	}

	for _, path := range pathsToTry {
		if path == "" {
			continue
		}
		content, err = os.ReadFile(path)
		if err == nil {
			break
		}
	}

	if err != nil {
		fileInfo.Lines = []LineInfo{{
			Number:       1,
			Content:      fmt.Sprintf("// File not found: %s (%s)", fileInfo.RelPath, err.Error()),
			Count:        0,
			LineStatus:   "not-tracked",
			IsExecutable: false,
		}}
		return
	}

	lines := strings.Split(string(content), "\n")

	// Create a map of existing coverage data
	coverageMap := make(map[int]*LineInfo)
	for i := range fileInfo.Lines {
		coverageMap[fileInfo.Lines[i].Number] = &fileInfo.Lines[i]
	}

	// Preserve the original coverage stats before rebuilding lines
	originalCovered := fileInfo.Covered
	originalUncovered := fileInfo.Uncovered

	// Rebuild the lines array with actual file content
	fileInfo.Lines = []LineInfo{}

	for i, line := range lines {
		lineNum := i + 1
		var lineInfo LineInfo

		if existing, exists := coverageMap[lineNum]; exists {
			// Use existing coverage data
			lineInfo = *existing
			lineInfo.Content = line

			if lineInfo.Count > 0 {
				lineInfo.LineStatus = "covered"
			} else if lineInfo.IsExecutable {
				lineInfo.LineStatus = "uncovered"
			} else {
				lineInfo.LineStatus = "not-tracked"
			}
		} else {
			// No coverage data for this line
			lineInfo = LineInfo{
				Number:       lineNum,
				Content:      line,
				Count:        0,
				IsExecutable: false,
				LineStatus:   classifyLine(line, nil),
			}
		}

		fileInfo.Lines = append(fileInfo.Lines, lineInfo)
	}

	// Restore the original coverage stats (don't recalculate)
	fileInfo.Covered = originalCovered
	fileInfo.Uncovered = originalUncovered

	// Recalculate coverage percentage
	total := fileInfo.Covered + fileInfo.Uncovered
	if total > 0 {
		fileInfo.Coverage = float64(fileInfo.Covered) / float64(total) * 100
	}
}

func createSafeFilename(relPath string) string {
	safe := strings.ReplaceAll(relPath, string(filepath.Separator), "_")
	safe = strings.ReplaceAll(safe, "/", "_")
	safe = strings.ReplaceAll(safe, "\\", "_")
	safe = strings.ReplaceAll(safe, ".", "_")
	safe = strings.ReplaceAll(safe, ":", "_")
	return safe
}

func isCGOAvailable() bool {
	cmd := exec.Command("go", "env", "CGO_ENABLED")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(output)) == "1"
}

func getGoVersion() string {
	cmd := exec.Command("go", "version")
	output, err := cmd.Output()
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(output))
}

func getAbsolutePath(path string) string {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return absPath
}

func generateHTMLReport(data *CoverageData) error {
	tmplContent := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Enhanced Test Coverage Report - {{.GoVersion}}</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
    <style>
        :root {
            --primary-blue: #2563eb;
            --primary-blue-dark: #1d4ed8;
            --secondary-blue: #dbeafe;
            --success-green: #059669;
            --warning-yellow: #d97706;
            --danger-red: #dc2626;
            --light-green: #ecfdf5;
            --light-yellow: #fffbeb;
            --light-red: #fef2f2;
            --gray-50: #f9fafb;
            --gray-100: #f3f4f6;
            --gray-800: #1f2937;
            --gray-600: #4b5563;
            --shadow-lg: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
            --shadow-xl: 0 20px 25px -5px rgba(0, 0, 0, 0.1), 0 10px 10px -5px rgba(0, 0, 0, 0.04);
        }
        
        .gradient-header {
            background: linear-gradient(135deg, var(--primary-blue) 0%, var(--primary-blue-dark) 100%);
        }
        
        .card {
            background: white;
            border-radius: 12px;
            box-shadow: var(--shadow-lg);
            transition: all 0.3s ease;
        }
        
        .card:hover {
            transform: translateY(-2px);
            box-shadow: var(--shadow-xl);
        }
        
        .coverage-excellent { color: var(--success-green); }
        .coverage-good { color: var(--warning-yellow); }
        .coverage-poor { color: var(--danger-red); }
        
        .bg-excellent { background-color: var(--light-green); }
        .bg-good { background-color: var(--light-yellow); }
        .bg-poor { background-color: var(--light-red); }
        
        .progress-bar {
            height: 8px;
            border-radius: 4px;
            overflow: hidden;
            background-color: #e5e7eb;
        }
        
        .progress-fill {
            height: 100%;
            transition: width 1s ease-out;
        }
        
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
            gap: 1.5rem;
        }
        
        .package-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
            gap: 1rem;
        }
        
        .animate-count-up {
            animation: countUp 1.5s ease-out;
        }
        
        @keyframes countUp {
            from { opacity: 0; transform: translateY(20px); }
            to { opacity: 1; transform: translateY(0); }
        }
        
        .table-container {
            border-radius: 12px;
            overflow: hidden;
            border: 1px solid #e5e7eb;
        }
        
        .table-header {
            background: linear-gradient(90deg, var(--gray-50) 0%, var(--gray-100) 100%);
        }
        
        .filter-btn {
            padding: 0.5rem 1rem;
            border-radius: 20px;
            border: 1px solid #d1d5db;
            background: white;
            color: var(--gray-600);
            font-size: 0.875rem;
            font-weight: 500;
            cursor: pointer;
            transition: all 0.2s;
        }
        
        .filter-btn:hover {
            background: var(--gray-50);
            border-color: var(--primary-blue);
        }
        
        .filter-btn.active {
            background: var(--primary-blue);
            color: white;
            border-color: var(--primary-blue);
        }
        
        .coverage-ring {
            width: 120px;
            height: 120px;
            border-radius: 50%;
            position: relative;
            display: flex;
            align-items: center;
            justify-content: center;
        }

        .trend-indicator {
            font-size: 1.2em;
        }
        
        .trend-up { color: var(--success-green); }
        .trend-down { color: var(--danger-red); }
        .trend-stable { color: var(--gray-600); }
    </style>
</head>
<body class="bg-gray-50 min-h-screen">
    <div class="gradient-header text-white py-12">
        <div class="container mx-auto px-6">
            <div class="text-center">
                <h1 class="text-4xl font-bold mb-4">🧪 Enhanced Test Coverage Report</h1>
                <p class="text-xl opacity-90 mb-2">{{.GoVersion}} • {{.BuildInfo.GOOS}}/{{.BuildInfo.GOARCH}}</p>
                <p class="opacity-75">Generated on {{.Timestamp}} • Coverage Mode: {{.CoverageMode}}</p>
                {{if .TrendData}}
                <div class="mt-4 flex justify-center items-center space-x-2">
                    <span class="opacity-90">Coverage Trend:</span>
                    <span class="trend-indicator trend-{{.TrendData.Trend}}">
                        {{if eq .TrendData.Trend "up"}}↗️ +{{printf "%.1f" .TrendData.TrendPercentage}}%
                        {{else if eq .TrendData.Trend "down"}}↘️ {{printf "%.1f" .TrendData.TrendPercentage}}%
                        {{else}}➡️ Stable{{end}}
                    </span>
                </div>
                {{end}}
            </div>
            
            <div class="flex justify-center space-x-8 mt-8">
                <div class="text-center">
                    <div class="text-2xl font-bold">{{.TotalFiles}}</div>
                    <div class="opacity-75">Files</div>
                </div>
                <div class="text-center">
                    <div class="text-2xl font-bold">{{len .PackageStats}}</div>
                    <div class="opacity-75">Packages</div>
                </div>
                <div class="text-center">
                    <div class="text-2xl font-bold">{{.TestsRun}}</div>
                    <div class="opacity-75">Tests</div>
                </div>
                <div class="text-center">
                    <div class="text-2xl font-bold">{{.ExecutionTime}}</div>
                    <div class="opacity-75">Duration</div>
                </div>
            </div>
        </div>
    </div>

    <div class="container mx-auto px-6 py-8">
        <div class="stats-grid mb-12">
            <div class="card p-8 text-center">
                <div class="coverage-ring mx-auto mb-6" style="background: conic-gradient({{if ge .Overall 90.0}}var(--success-green){{else if ge .Overall 70.0}}var(--warning-yellow){{else}}var(--danger-red){{end}} {{.Overall}}%, #e5e7eb {{.Overall}}%);">
                    <div class="bg-white rounded-full w-24 h-24 flex items-center justify-content">
                        <div class="text-center w-full">
                            <div class="text-2xl font-bold {{if ge .Overall 90.0}}coverage-excellent{{else if ge .Overall 70.0}}coverage-good{{else}}coverage-poor{{end}} animate-count-up">
                                {{printf "%.1f" .Overall}}%
                            </div>
                        </div>
                    </div>
                </div>
                <h3 class="text-lg font-semibold text-gray-800 mb-2">Overall Coverage</h3>
                <p class="text-gray-600 text-sm">{{.CoveredLines}} of {{add .CoveredLines .UncoveredLines}} statements covered</p>
                {{if .TrendData}}
                <p class="text-xs text-gray-500 mt-2">Previous: {{printf "%.1f" .TrendData.PreviousCoverage}}%</p>
                {{end}}
            </div>

            <div class="card p-8 text-center">
                <div class="text-4xl font-bold text-green-600 mb-4 animate-count-up">{{.TestsPassed}}</div>
                <h3 class="text-lg font-semibold text-gray-800 mb-2">Tests Passed</h3>
                <p class="text-gray-600 text-sm mb-4">out of {{.TestsRun}} total tests</p>
                <div class="space-y-2">
                    {{if gt .TestsFailed 0}}
                    <div class="bg-red-100 text-red-800 px-3 py-1 rounded-full text-sm inline-block mr-2">
                        {{.TestsFailed}} failed
                    </div>
                    {{end}}
                    {{if gt .TestsSkipped 0}}
                    <div class="bg-yellow-100 text-yellow-800 px-3 py-1 rounded-full text-sm inline-block mr-2">
                        {{.TestsSkipped}} skipped
                    </div>
                    {{end}}
                    {{if and (eq .TestsFailed 0) (eq .TestsSkipped 0)}}
                    <div class="bg-green-100 text-green-800 px-3 py-1 rounded-full text-sm inline-block">
                        All tests passing! 🎉
                    </div>
                    {{end}}
                </div>
            </div>

            <div class="card p-8 text-center">
                <div class="text-4xl mb-4">🏗️</div>
                <h3 class="text-lg font-semibold text-gray-800 mb-2">Build Info</h3>
                <div class="text-sm text-gray-600 space-y-1">
                    <div>{{.BuildInfo.GOOS}}/{{.BuildInfo.GOARCH}}</div>
                    <div>CGO: {{if .BuildInfo.CGOEnabled}}Enabled{{else}}Disabled{{end}}</div>
                    <div class="text-xs">{{.GoVersion}}</div>
                </div>
            </div>

            <div class="card p-8 text-center">
                <div class="text-4xl mb-4">
                    {{if eq .RaceDetection "Enabled"}}
                    <span class="text-green-600">✅</span>
                    {{else}}
                    <span class="text-yellow-600">⚠️</span>
                    {{end}}
                </div>
                <h3 class="text-lg font-semibold text-gray-800 mb-2">Race Detection</h3>
                <p class="text-gray-600 text-sm">{{.RaceDetection}}</p>
            </div>
        </div>

        {{if .TrendData}}
        <div class="card mb-12 overflow-hidden">
            <div class="gradient-header text-white p-6">
                <h2 class="text-2xl font-bold">📈 Coverage Trend</h2>
                <p class="opacity-75">Coverage history over time</p>
            </div>
            <div class="p-6">
                <div class="h-64">
                    <canvas id="trendChart"></canvas>
                </div>
            </div>
        </div>
        {{end}}

        <div class="card overflow-hidden">
            <div class="table-header p-6 border-b border-gray-200">
                <div class="flex flex-col lg:flex-row lg:justify-between lg:items-center space-y-4 lg:space-y-0">
                    <div>
                        <h2 class="text-2xl font-bold text-gray-800">📁 File Coverage Details</h2>
                        <p class="text-gray-600">Enhanced analysis with complexity metrics and test file detection</p>
                    </div>
                    <div class="flex flex-wrap gap-3">
                        <div class="relative">
                            <input type="text" id="searchInput" placeholder="🔍 Search files..." 
                                    class="pl-4 pr-10 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent">
                        </div>
                        <select id="packageFilter" class="px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500">
                            <option value="all">All Packages</option>
                            {{range .PackageStats}}
                            <option value="{{.Name}}">{{.Name}}</option>
                            {{end}}
                        </select>
                    </div>
                </div>
                <div class="flex flex-wrap gap-2 mt-4">
                    <button class="filter-btn active" data-filter="all">All Files ({{.TotalFiles}})</button>
                    <button class="filter-btn" data-filter="excellent">Excellent ≥90%</button>
                    <button class="filter-btn" data-filter="good">Good 70-89%</button>
                    <button class="filter-btn" data-filter="poor">Poor &lt;70%</button>
                    <button class="filter-btn" data-filter="no-tests">No Tests</button>
                </div>
            </div>

            <div class="overflow-x-auto">
                <table class="w-full">
                    <thead class="table-header border-b border-gray-200">
                        <tr>
                            <th class="px-6 py-3 text-left text-xs font-semibold text-gray-800 uppercase tracking-wider">File</th>
                            <th class="px-6 py-3 text-left text-xs font-semibold text-gray-800 uppercase tracking-wider">Package</th>
                            <th class="px-6 py-3 text-left text-xs font-semibold text-gray-800 uppercase tracking-wider">Coverage</th>
                            <th class="px-6 py-3 text-left text-xs font-semibold text-gray-800 uppercase tracking-wider">Functions</th>
                            <th class="px-6 py-3 text-left text-xs font-semibold text-gray-800 uppercase tracking-wider">Complexity</th>
                            <th class="px-6 py-3 text-left text-xs font-semibold text-gray-800 uppercase tracking-wider">Test File</th>
                            <th class="px-6 py-3 text-left text-xs font-semibold text-gray-800 uppercase tracking-wider">Status</th>
                        </tr>
                    </thead>
                    <tbody id="filesTableBody" class="bg-white divide-y divide-gray-200">
                        {{range .Files}}
                        <tr class="file-row hover:bg-gray-50 transition-colors duration-200" 
                            data-coverage="{{.Coverage}}" 
                            data-package="{{.Package}}"
                            data-name="{{.Name}}"
                            data-has-tests="{{.TestFileExists}}">
                            <td class="px-6 py-4">
                                <div class="flex items-start">
                                    <a href="files/{{createSafeFilename .RelPath}}.html" 
                                       class="text-blue-600 hover:text-blue-800 font-medium hover:underline flex items-center transition-colors">
                                        <svg class="w-4 h-4 mr-2 flex-shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path>
                                        </svg>
                                        <div class="min-w-0">
                                            <div class="truncate">{{.Name}}</div>
                                            <div class="text-xs text-gray-500 truncate">{{.RelPath}}</div>
                                            {{if .FileSize}}
                                            <div class="text-xs text-gray-400">{{formatBytes .FileSize}}</div>
                                            {{end}}
                                        </div>
                                    </a>
                                </div>
                            </td>
                            <td class="px-6 py-4 whitespace-nowrap">
                                <span class="px-2 py-1 bg-blue-100 text-blue-800 rounded-full text-xs">{{.Package}}</span>
                            </td>
                            <td class="px-6 py-4 whitespace-nowrap">
                                <div class="flex items-center">
                                    <span class="text-lg font-semibold mr-2 {{if ge .Coverage 90.0}}text-green-600{{else if ge .Coverage 70.0}}text-yellow-600{{else}}text-red-600{{end}}">
                                        {{printf "%.1f" .Coverage}}%
                                    </span>
                                    <div class="progress-bar w-16">
                                        <div class="progress-fill {{if ge .Coverage 90.0}}bg-green-500{{else if ge .Coverage 70.0}}bg-yellow-500{{else}}bg-red-500{{end}}" 
                                             style="width: {{.Coverage}}%"></div>
                                    </div>
                                </div>
                            </td>
                            <td class="px-6 py-4 whitespace-nowrap text-center">
                                <span class="text-gray-800 font-medium">{{.Functions}}</span>
                            </td>
                            <td class="px-6 py-4 whitespace-nowrap text-center">
                                <div class="text-sm">
                                    <div class="text-purple-600 font-medium">{{.Complexity}}</div>
                                    {{if gt .CyclomaticComplexity 0}}
                                    <div class="text-xs text-gray-500">CC: {{.CyclomaticComplexity}}</div>
                                    {{end}}
                                </div>
                            </td>
                            <td class="px-6 py-4 whitespace-nowrap text-center">
                                {{if .TestFileExists}}
                                <span class="text-green-600">✅</span>
                                {{else}}
                                <span class="text-red-600">❌</span>
                                {{end}}
                            </td>
                            <td class="px-6 py-4 whitespace-nowrap">
                                <span class="px-3 py-1 text-xs font-semibold rounded-full 
                                    {{if ge .Coverage 90.0}}bg-green-100 text-green-800
                                    {{else if ge .Coverage 70.0}}bg-yellow-100 text-yellow-800
                                    {{else}}bg-red-100 text-red-800{{end}}">
                                    {{if ge .Coverage 90.0}}Excellent{{else if ge .Coverage 70.0}}Good{{else}}Needs Work{{end}}
                                </span>
                            </td>
                        </tr>
                        {{end}}
                    </tbody>
                </table>
            </div>

            <div id="noResults" class="hidden text-center py-16">
                <div class="text-gray-500">
                    <div class="text-5xl mb-6">🔍</div>
                    <p class="text-lg">No files match your search criteria</p>
                    <p class="text-sm mt-2 text-gray-400">Try adjusting your filters or search terms</p>
                </div>
            </div>
        </div>

        <div class="text-center mt-16">
            <div class="card p-6">
                <p class="text-lg text-gray-800 mb-4">Generated by Enhanced Go Test Coverage Suite 🚀</p>
                <div class="flex justify-center space-x-4 text-gray-600 text-sm flex-wrap">
                    <span>{{.GoVersion}}</span>
                    <span>•</span>
                    <span>{{.BuildInfo.GOOS}}/{{.BuildInfo.GOARCH}}</span>
                    <span>•</span>
                    <span>Coverage Mode: {{.CoverageMode}}</span>
                    <span>•</span>
                    <span>{{.Timestamp}}</span>
                </div>
                <div class="mt-4 flex justify-center space-x-4 text-sm">
                    <a href="coverage.json" class="text-blue-600 hover:underline">📊 JSON Data</a>
                    <a href="badges/badge.json" class="text-blue-600 hover:underline">🏷️ Badge Data</a>
                    {{if .TrendData}}
                    <a href="history/trend.json" class="text-blue-600 hover:underline">📈 Trend History</a>
                    {{end}}
                </div>
            </div>
        </div>
    </div>

    <script>
        document.addEventListener('DOMContentLoaded', function() {
            initializeAnimations();
            setupEventListeners();
            {{if .TrendData}}
            setupTrendChart();
            {{end}}
        });

        function initializeAnimations() {
            setTimeout(() => {
                document.querySelectorAll('.progress-fill').forEach(bar => {
                    bar.style.transition = 'width 1s ease-out';
                });
            }, 500);
        }

        function setupEventListeners() {
            const searchInput = document.getElementById('searchInput');
            const packageFilter = document.getElementById('packageFilter');
            const filterButtons = document.querySelectorAll('.filter-btn');

            searchInput.addEventListener('input', debounce(filterFiles, 300));
            packageFilter.addEventListener('change', filterFiles);
            
            filterButtons.forEach(btn => {
                btn.addEventListener('click', function() {
                    filterButtons.forEach(b => b.classList.remove('active'));
                    this.classList.add('active');
                    filterFiles();
                });
            });
        }

        function filterFiles() {
            const searchTerm = document.getElementById('searchInput').value.toLowerCase();
            const packageFilter = document.getElementById('packageFilter').value;
            const activeFilter = document.querySelector('.filter-btn.active').getAttribute('data-filter');
            const rows = document.querySelectorAll('.file-row');
            let visibleCount = 0;

            rows.forEach(row => {
                const fileName = row.getAttribute('data-name').toLowerCase();
                const filePackage = row.getAttribute('data-package');
                const coverage = parseFloat(row.getAttribute('data-coverage'));
                const hasTests = row.getAttribute('data-has-tests') === 'true';
                
                let show = true;

                if (searchTerm && !fileName.includes(searchTerm)) {
                    show = false;
                }

                if (packageFilter !== 'all' && filePackage !== packageFilter) {
                    show = false;
                }

                if (activeFilter !== 'all') {
                    switch(activeFilter) {
                        case 'excellent':
                            show = show && coverage >= 90;
                            break;
                        case 'good':
                            show = show && coverage >= 70 && coverage < 90;
                            break;
                        case 'poor':
                            show = show && coverage < 70;
                            break;
                        case 'no-tests':
                            show = show && !hasTests;
                            break;
                    }
                }

                if (show) {
                    row.style.display = '';
                    visibleCount++;
                } else {
                    row.style.display = 'none';
                }
            });

            const noResults = document.getElementById('noResults');
            const tableBody = document.getElementById('filesTableBody');
            
            if (visibleCount === 0) {
                noResults.classList.remove('hidden');
                tableBody.style.display = 'none';
            } else {
                noResults.classList.add('hidden');
                tableBody.style.display = '';
            }
        }

        {{if .TrendData}}
        function setupTrendChart() {
            const ctx = document.getElementById('trendChart').getContext('2d');
            const history = {{json .TrendData.History}};
            
            new Chart(ctx, {
                type: 'line',
                data: {
                    labels: history.map(h => new Date(h.timestamp).toLocaleDateString()),
                    datasets: [{
                        label: 'Coverage %',
                        data: history.map(h => h.coverage),
                        borderColor: 'rgb(37, 99, 235)',
                        backgroundColor: 'rgba(37, 99, 235, 0.1)',
                        fill: true,
                        tension: 0.4
                    }]
                },
                options: {
                    responsive: true,
                    maintainAspectRatio: false,
                    scales: {
                        y: {
                            beginAtZero: true,
                            max: 100,
                            ticks: {
                                callback: function(value) {
                                    return value + '%';
                                }
                            }
                        }
                    },
                    plugins: {
                        legend: {
                            display: false
                        }
                    }
                }
            });
        }
        {{end}}

        function debounce(func, wait) {
            let timeout;
            return function executedFunction(...args) {
                const later = () => {
                    clearTimeout(timeout);
                    func(...args);
                };
                clearTimeout(timeout);
                timeout = setTimeout(later, wait);
            };
        }
    </script>
</body>
</html>`

	tmpl, err := template.New("coverage").Funcs(template.FuncMap{
		"replace":            strings.ReplaceAll,
		"createSafeFilename": createSafeFilename,
		"add":                func(a, b int) int { return a + b },
		"json": func(v interface{}) string {
			if b, err := json.Marshal(v); err == nil {
				return string(b)
			}
			return "[]"
		},
		"formatBytes": func(bytes int64) string {
			const unit = 1024
			if bytes < unit {
				return fmt.Sprintf("%d B", bytes)
			}
			div, exp := int64(unit), 0
			for n := bytes / unit; n >= unit; n /= unit {
				div *= unit
				exp++
			}
			return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
		},
	}).Parse(tmplContent)

	if err != nil {
		return fmt.Errorf("failed to parse template: %v", err)
	}

	outputFile, err := os.Create("test/coverage/coverage.html")
	if err != nil {
		return fmt.Errorf("failed to create HTML file: %v", err)
	}
	defer outputFile.Close()

	return tmpl.Execute(outputFile, data)
}

func generateFileReports(data *CoverageData) error {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 10)

	for _, file := range data.Files {
		wg.Add(1)
		go func(f FileInfo) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			if err := generateFileDetailReport(f, data.Timestamp); err != nil {
				log.Printf("Failed to generate report for %s: %v", f.Name, err)
			}
		}(file)
	}

	wg.Wait()
	return nil
}

func generateFileDetailReport(file FileInfo, timestamp string) error {
	safeFilename := createSafeFilename(file.RelPath)
	outputPath := filepath.Join("test/coverage/files", safeFilename+".html")

	tmplContent := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.Name}} - Enhanced Coverage Report</title>
    <script src="https://cdn.tailwindcss.com"></script>
    <style>
        :root {
            --covered-bg: #dcfce7;
            --covered-border: #22c55e;
            --uncovered-bg: #fecaca;
            --uncovered-border: #ef4444;
            --not-tracked-bg: #f3f4f6;
            --not-tracked-border: #d1d5db;
        }
        
        .gradient-header {
            background: linear-gradient(135deg, #2563eb 0%, #1d4ed8 100%);
        }
        
        .card {
            background: white;
            border-radius: 12px;
            box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
            transition: all 0.3s ease;
        }
        
        .line-covered { 
            background: linear-gradient(90deg, var(--covered-bg) 0%, rgba(220, 252, 231, 0.2) 100%); 
            border-left: 4px solid var(--covered-border);
        }
        
        .line-uncovered { 
            background: linear-gradient(90deg, var(--uncovered-bg) 0%, rgba(254, 202, 202, 0.2) 100%); 
            border-left: 4px solid var(--uncovered-border);
        }
        
        .line-not-tracked { 
            background: var(--not-tracked-bg); 
            border-left: 4px solid var(--not-tracked-border);
            opacity: 0.8;
        }
        
        .line-number { 
            min-width: 70px; 
            text-align: right; 
            padding-right: 1rem; 
            font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
            font-size: 12px;
            user-select: none;
            font-weight: 500;
        }
        
        .code-content {
            font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
            font-size: 13px;
            line-height: 1.6;
            white-space: pre;
            overflow-x: auto;
            flex: 1;
            padding: 0 1rem;
        }
        
        .code-line {
            display: flex;
            min-height: 26px;
            align-items: center;
            transition: all 0.2s ease;
            margin: 1px 0;
        }
        
        .code-line:hover {
            transform: translateX(4px);
            box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
            z-index: 1;
            position: relative;
        }
        
        .coverage-count {
            background: #22c55e;
            color: white;
            padding: 3px 8px;
            border-radius: 12px;
            font-size: 10px;
            font-weight: bold;
            margin-left: 8px;
            margin-right: 12px;
            min-width: 35px;
            text-align: center;
            display: inline-block;
        }
        
        .uncovered-count {
            background: #ef4444;
            color: white;
            padding: 3px 8px;
            border-radius: 12px;
            font-size: 10px;
            font-weight: bold;
            margin-left: 8px;
            margin-right: 12px;
            text-align: center;
            display: inline-block;
        }
        
        .progress-bar {
            height: 10px;
            border-radius: 5px;
            overflow: hidden;
            background-color: #e5e7eb;
        }
        
        .progress-fill {
            height: 100%;
            transition: width 1.5s ease-out;
        }
        
        .stats-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
            gap: 1rem;
        }
        
        .legend-item {
            display: flex;
            align-items: center;
            padding: 8px 12px;
            border-radius: 8px;
            border: 2px solid transparent;
            transition: all 0.2s;
        }
        
        .legend-item:hover {
            transform: translateY(-2px);
            box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
        }
        
        .legend-indicator {
            width: 16px;
            height: 16px;
            border-radius: 3px;
            margin-right: 10px;
            flex-shrink: 0;
        }
        
        .line-stats {
            display: flex;
            align-items: center;
            gap: 12px;
            margin-top: 16px;
            padding: 12px;
            background: #f8fafc;
            border-left: 4px solid #3b82f6;
            border-radius: 8px;
        }
        
        .stat-item {
            text-align: center;
            min-width: 60px;
        }
        
        .stat-number {
            font-size: 18px;
            font-weight: bold;
            display: block;
        }
        
        .stat-label {
            font-size: 11px;
            color: #6b7280;
            text-transform: uppercase;
            letter-spacing: 0.5px;
        }
    </style>
</head>
<body class="bg-gray-50 min-h-screen">
    <div class="bg-white shadow-sm border-b border-gray-200 py-4">
        <div class="container mx-auto px-6">
            <div class="flex items-center justify-between">
                <a href="../coverage.html" class="inline-flex items-center px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg transition-colors group">
                    <svg class="w-4 h-4 mr-2 group-hover:-translate-x-1 transition-transform" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7"></path>
                    </svg>
                    Back to Overview
                </a>
                <div class="text-gray-600 text-sm">
                    Generated on {{.Timestamp}}
                </div>
            </div>
        </div>
    </div>

    <div class="container mx-auto px-6 py-8">
        <div class="card p-8 mb-8">
            <div class="flex flex-col xl:flex-row xl:justify-between xl:items-start gap-6">
                <div class="flex-1">
                    <div class="flex items-center mb-4">
                        <svg class="w-8 h-8 mr-3 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path>
                        </svg>
                        <h1 class="text-3xl font-bold text-gray-800">{{.Name}}</h1>
                        {{if .TestFileExists}}
                        <span class="ml-3 px-2 py-1 bg-green-100 text-green-800 rounded-full text-sm">Has Tests</span>
                        {{else}}
                        <span class="ml-3 px-2 py-1 bg-red-100 text-red-800 rounded-full text-sm">No Tests</span>
                        {{end}}
                    </div>
                    <p class="text-gray-600 mb-2">{{.RelPath}}</p>
                    <div class="flex flex-wrap items-center gap-4 mb-4">
                        <span class="px-3 py-1 bg-blue-100 text-blue-800 rounded-full text-sm font-medium">{{.Package}}</span>
                        <span class="text-gray-600 text-sm">{{.Functions}} functions</span>
                        <span class="text-gray-600 text-sm">Complexity: {{.Complexity}}</span>
                        {{if gt .CyclomaticComplexity 0}}
                        <span class="text-gray-600 text-sm">Cyclomatic: {{.CyclomaticComplexity}}</span>
                        {{end}}
                        {{if .FileSize}}
                        <span class="text-gray-600 text-sm">{{formatBytes .FileSize}}</span>
                        {{end}}
                    </div>
                    {{if .LastModified}}
                    <p class="text-gray-500 text-sm">Last modified: {{.LastModified}}</p>
                    {{end}}
                </div>
                
                <div class="text-center xl:text-right">
                    <div class="text-5xl font-bold {{if ge .Coverage 90.0}}text-green-600{{else if ge .Coverage 70.0}}text-yellow-600{{else}}text-red-600{{end}} mb-2">
                        {{printf "%.1f" .Coverage}}%
                    </div>
                    <p class="text-gray-600 mb-4">Executable Lines Coverage</p>
                    <div class="stats-grid mb-4">
                        <div class="text-center">
                            <div class="text-xl font-semibold text-green-600">{{.Covered}}</div>
                            <div class="text-xs text-gray-500">Covered</div>
                        </div>
                        <div class="text-center">
                            <div class="text-xl font-semibold text-red-600">{{.Uncovered}}</div>
                            <div class="text-xs text-gray-500">Uncovered</div>
                        </div>
                        <div class="text-center">
                            <div class="text-xl font-semibold text-purple-600">{{add .Covered .Uncovered}}</div>
                            <div class="text-xs text-gray-500">Executable</div>
                        </div>
                    </div>
                    <div class="progress-bar w-64 mx-auto xl:mx-0">
                        <div class="progress-fill {{if ge .Coverage 90.0}}bg-green-500{{else if ge .Coverage 70.0}}bg-yellow-500{{else}}bg-red-500{{end}}" 
                             style="width: {{.Coverage}}%"></div>
                    </div>
                </div>
            </div>
        </div>

        <div class="card overflow-hidden">
            <div class="gradient-header text-white p-6">
                <h2 class="text-xl font-bold">Line-by-Line Coverage Analysis</h2>
                <p class="opacity-75">Detailed coverage analysis showing tracked vs non-tracked lines</p>
            </div>
            
            <div class="bg-gray-50 border-b border-gray-200 p-6">
                <h3 class="text-sm font-semibold text-gray-800 mb-4">Coverage Legend:</h3>
                <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-3">
                    <div class="legend-item" style="background: var(--covered-bg); border-color: var(--covered-border);">
                        <div class="legend-indicator" style="background: var(--covered-border);"></div>
                        <span class="font-medium text-green-800">Covered</span>
                    </div>
                    <div class="legend-item" style="background: var(--uncovered-bg); border-color: var(--uncovered-border);">
                        <div class="legend-indicator" style="background: var(--uncovered-border);"></div>
                        <span class="font-medium text-red-800">Not Covered</span>
                    </div>
                    <div class="legend-item" style="background: var(--not-tracked-bg); border-color: var(--not-tracked-border);">
                        <div class="legend-indicator" style="background: var(--not-tracked-border);"></div>
                        <span class="font-medium text-gray-600">Not Tracked</span>
                    </div>
                </div>
            </div>
            
            <div class="overflow-x-auto">
                <div class="bg-white">
                    {{range .Lines}}
                    <div class="code-line line-{{.LineStatus}}">
                        <span class="line-number">{{.Number}}</span>
                        <span class="code-content">{{.Content}}</span>
                        <div class="flex items-center">
                            {{if eq .LineStatus "covered"}}
                                <span class="coverage-count">{{.Count}}×</span>
                            {{else if eq .LineStatus "uncovered"}}
                                <span class="uncovered-count">0×</span>
                            {{end}}
                            {{if .Function}}
                                <span class="text-indigo-600 text-xs ml-2 font-medium">{{.Function}}</span>
                            {{end}}
                        </div>
                    </div>
                    {{end}}
                </div>
            </div>
        </div>
    </div>
    
    <script>
        document.addEventListener('DOMContentLoaded', function() {
            setTimeout(() => {
                const progressBar = document.querySelector('.progress-fill');
                if (progressBar) {
                    progressBar.style.transition = 'width 1.5s ease-out';
                }
            }, 500);
        });
    </script>
</body>
</html>`

	tmpl, err := template.New("fileCoverage").Funcs(template.FuncMap{
		"add":       func(a, b int) int { return a + b },
		"hasPrefix": strings.HasPrefix,
		"hasSuffix": strings.HasSuffix,
		"contains":  strings.Contains,
		"trim":      strings.TrimSpace,
		"formatBytes": func(bytes int64) string {
			const unit = 1024
			if bytes < unit {
				return fmt.Sprintf("%d B", bytes)
			}
			div, exp := int64(unit), 0
			for n := bytes / unit; n >= unit; n /= unit {
				div *= unit
				exp++
			}
			return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
		},
	}).Parse(tmplContent)

	if err != nil {
		return fmt.Errorf("failed to parse file template: %v", err)
	}

	outputFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create file report %s: %v", outputPath, err)
	}
	defer outputFile.Close()

	return tmpl.Execute(outputFile, struct {
		FileInfo
		Timestamp string
	}{file, timestamp})
}

func generateJSONReport(data *CoverageData) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %v", err)
	}

	err = os.WriteFile("test/coverage/coverage.json", jsonData, 0644)
	if err != nil {
		return fmt.Errorf("failed to write JSON file: %v", err)
	}

	return nil
}

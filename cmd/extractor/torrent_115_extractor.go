package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func main() {
	torrentDir := "F:/JAVX/TT3"
	outputFile := "115_video_links.txt"

	// Check if torrent directory exists
	if _, err := os.Stat(torrentDir); os.IsNotExist(err) {
		fmt.Printf("Error: Directory '%s' does not exist\n", torrentDir)
		return
	}

	// Regular expression to extract series from folder name
	seriesPattern := regexp.MustCompile(`^(\d*[a-zA-Z]+)`)

	// Map to group links by series
	linksBySeries := make(map[string][]string)
	totalLinks := 0
	foldersWithoutLinks := 0
	totalFolders := 0
	var seriesNames []string

	// Walk through all subdirectories in torrent folder
	err := filepath.Walk(torrentDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip the root torrent directory
		if path == torrentDir {
			return nil
		}

		// Only process directories
		if !info.IsDir() {
			return nil
		}

		totalFolders++
		folderName := info.Name()

		// Remove _4K or _4k suffix if present to get the correct txt filename
		txtBaseName := folderName
		if strings.HasSuffix(strings.ToLower(folderName), "_4k") {
			txtBaseName = folderName[:len(folderName)-3]
		}

		txtFile := filepath.Join(path, txtBaseName+".txt")

		// Check if corresponding text file exists
		if _, err := os.Stat(txtFile); os.IsNotExist(err) {
			foldersWithoutLinks++
			fmt.Printf("Warning: No text file found for folder '%s' (looking for %s.txt)\n", folderName, txtBaseName)
			return nil
		}

		// Extract series from folder name
		series := extractSeries(txtBaseName, seriesPattern)
		if series == "" {
			series = "unknown"
		}

		// Extract 115 video links from the text file
		links := extract115VideoLinks(txtFile)

		if len(links) == 0 {
			foldersWithoutLinks++
			fmt.Printf("Processed folder '%s': no 115 video links found\n", folderName)
		} else {
			// Add links to the corresponding series group
			linksBySeries[series] = append(linksBySeries[series], links...)
			totalLinks += len(links)
			// fmt.Printf("Processed folder '%s' (series: %s): found %d video links\n", folderName, series, len(links))
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error walking directory: %v\n", err)
		return
	}

	// Write all links to output file grouped by series
	if totalLinks > 0 {
		output, err := os.Create(outputFile)
		if err != nil {
			fmt.Printf("Error creating output file: %v\n", err)
			return
		}
		defer output.Close()

		writer := bufio.NewWriter(output)

		// Sort series names for consistent output

		for series := range linksBySeries {
			seriesNames = append(seriesNames, series)
		}
		sort.Strings(seriesNames)

		// Write links grouped by series
		for i, series := range seriesNames {
			if i > 0 {
				fmt.Fprintln(writer) // Add empty line between series
			}

			fmt.Fprintf(writer, "=== %s Series ===\n", strings.ToUpper(series))
			for _, link := range linksBySeries[series] {
				fmt.Fprintln(writer, link)
			}
		}

		writer.Flush()

		fmt.Printf("\nSuccessfully saved %d links from %d series to '%s'\n", totalLinks, len(seriesNames), outputFile)
	} else {
		fmt.Println("\nNo 115 video ed2k links found")
	}

	// Print summary statistics
	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Total folders processed: %d\n", totalFolders)
	fmt.Printf("Total 115 video links found: %d\n", totalLinks)
	fmt.Printf("Folders without corresponding links: %d\n", foldersWithoutLinks)
	fmt.Printf("Series found: %d\n", len(linksBySeries))

	if totalFolders > 0 {
		successRate := float64(totalFolders-foldersWithoutLinks) / float64(totalFolders) * 100
		fmt.Printf("\nSuccess rate: %.1f%%\n", successRate)
	}
}

// extractSeries extracts the series prefix from a folder name
func extractSeries(folderName string, pattern *regexp.Regexp) string {
	matches := pattern.FindStringSubmatch(folderName)
	if len(matches) > 1 {
		return strings.ToLower(matches[1])
	}
	return ""
}

// extract115VideoLinks extracts 115 video ed2k links from a text file
func extract115VideoLinks(filePath string) []string {
	file, err := os.Open(filePath)
	if err != nil {
		fmt.Printf("Error opening file '%s': %v\n", filePath, err)
		return nil
	}
	defer file.Close()

	var links []string
	scanner := bufio.NewScanner(file)
	in115Section := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// Check for 115 section markers
		if strings.Contains(line, "115雲播放地址：") || strings.Contains(line, "115視頻格式離綫下載地址：") {
			in115Section = true
			continue
		}

		// Check for other section markers that end the 115 section
		if strings.Contains(line, "1fichier下载地址：") ||
			strings.Contains(line, "115壓縮包格式離綫下載地址：") ||
			strings.Contains(line, "115sha1轉存地址：") {
			in115Section = false
			continue
		}

		// Extract ed2k links only when in 115 video section
		if in115Section && strings.HasPrefix(line, "ed2k://") {
			links = append(links, line)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file '%s': %v\n", filePath, err)
	}

	return links
}

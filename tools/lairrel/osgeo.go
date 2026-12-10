package main

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

// upstreamFuncs find the version of an extension for one PostgreSQL major on a platform with an
// upstream of its own (platformConfig.Upstream). lines are the package's release lines.
var upstreamFuncs = map[string]func(extension, major string, lines []string) (string, error){
	"osgeo-bundle": osgeoBundleVersion,
}

const osgeoWindows = "https://download.osgeo.org/postgis/windows/"

var osgeoBundle = regexp.MustCompile(`postgis-bundle-pg(\d+)-(\d+\.\d+\.\d+)x64\.zip"`)

type osgeoBundleEntry struct {
	version, url string
	current      bool
}

// osgeoBundles lists OSGeo's PostGIS bundles for Windows of a major, newest first: the ones its
// folder holds now and the older ones in archive/.
func osgeoBundles(major string) ([]osgeoBundleEntry, error) {
	var out []osgeoBundleEntry
	seen := map[string]bool{}
	for _, dir := range []string{"", "archive/"} {
		page, err := getText(osgeoWindows + "pg" + major + "/" + dir)
		if err != nil {
			if dir == "" {
				return nil, err
			}
			continue // no archive/ for this major
		}
		for _, m := range osgeoBundle.FindAllStringSubmatch(page, -1) {
			if m[1] != major || seen[m[2]] {
				continue
			}
			seen[m[2]] = true
			name := strings.TrimSuffix(m[0], `"`)
			out = append(out, osgeoBundleEntry{m[2], osgeoWindows + "pg" + major + "/" + dir + name, dir == ""})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no PostGIS bundle for PostgreSQL %s on download.osgeo.org", major)
	}
	slices.SortFunc(out, func(a, b osgeoBundleEntry) int { return cmpVersion(b.version, a.version) })
	return out, nil
}

var pgroutingSQL = regexp.MustCompile(`(?:^|/)pgrouting--(\d+\.\d+\.\d+)\.sql$`)

// osgeoBundleVersion is the version of PostGIS (the bundle's own) or pgRouting (which comes in the
// bundle, with its version only in its file names) in OSGeo's bundle of a major. For PostGIS it is
// the newest bundle within the package's lines: the folder only has the current one, and archive/
// keeps the ones a pinned line still needs. For pgRouting it reads the current bundle's file list
// only, with range requests: bundles are ~120 MB.
func osgeoBundleVersion(extension, major string, lines []string) (string, error) {
	bundles, err := osgeoBundles(major)
	if err != nil {
		return "", err
	}
	if extension == "postgis" {
		for _, b := range bundles {
			if slices.ContainsFunc(lines, func(l string) bool { return inLine(b.version, l) }) {
				return b.version, nil
			}
		}
		return bundles[0].version, nil // none in lines: the caller warns
	}
	if extension != "pgrouting" {
		return "", fmt.Errorf("OSGeo's bundle has no %s", extension)
	}
	// pgrouting/windows/fetch.sh downloads the current bundle (no version given): read that one.
	current := bundles[0]
	for _, b := range bundles {
		if b.current {
			current = b
			break
		}
	}
	if !current.current {
		return "", fmt.Errorf("no current PostGIS bundle for PostgreSQL %s", major)
	}
	files, err := remoteZipFiles(current.url)
	if err != nil {
		return "", err
	}
	for _, f := range files {
		if m := pgroutingSQL.FindStringSubmatch(f); m != nil {
			return m[1], nil
		}
	}
	return "", fmt.Errorf("no pgRouting in %s", current.url)
}

// remoteZipFiles lists the files of a zip archive on a server that answers range requests,
// reading its central directory only.
func remoteZipFiles(url string) ([]string, error) {
	resp, err := httpClient.Head(url)
	if err != nil {
		return nil, err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength <= 0 {
		return nil, fmt.Errorf("HEAD %s: %s", url, resp.Status)
	}
	r, err := zip.NewReader(rangeReader{url}, resp.ContentLength)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", url, err)
	}
	var names []string
	for _, f := range r.File {
		names = append(names, strings.ReplaceAll(f.Name, "\\", "/"))
	}
	return names, nil
}

// rangeReader reads a remote file with HTTP range requests.
type rangeReader struct{ url string }

func (r rangeReader) ReadAt(p []byte, off int64) (int, error) {
	req, err := http.NewRequest("GET", r.url, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", off, off+int64(len(p))-1))
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return 0, fmt.Errorf("GET %s (range): %s", r.url, resp.Status)
	}
	n, err := io.ReadFull(resp.Body, p)
	if err == io.ErrUnexpectedEOF {
		err = io.EOF
	}
	return n, err
}

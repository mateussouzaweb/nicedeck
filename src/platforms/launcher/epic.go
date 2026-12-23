package launcher

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/mateussouzaweb/nicedeck/src/cli"
	"github.com/mateussouzaweb/nicedeck/src/fs"
	"github.com/mateussouzaweb/nicedeck/src/packaging/proton"
	"github.com/mateussouzaweb/nicedeck/src/programs"
)

// Epic catalog cache struct
// Used to retrieve the title for the game via lookup
// Declares only relevant fields to reduce struct
type EpicCatalogCache struct {
	Items map[string]struct {
		Item struct {
			ID        string `json:"id"`
			Namespace string `json:"namespace"`
			Title     string `json:"title"`
		} `json:"item"`
	} `json:"items"`
}

// Epic installation struct
// Extracted from installations.jsonl lines
type EpicInstallation struct {
	InstallationID   string `json:"installationId"`
	Complete         bool   `json:"complete"`
	Dir              string `json:"dir"`
	Namespace        string `json:"namespace"`
	ItemID           string `json:"itemId"`
	ArtifactID       string `json:"artifactId"`
	LaunchExecutable string `json:"launchExecutable"`
	LaunchCommand    string `json:"launchCommand"`
	WrittenAt        string `json:"writtenAt"`
}

// Custom Epic game data struct
// Contains merged information from EpicInstallation and EpicCatalogCache
type EpicGameData struct {
	Namespace        string `json:"namespace"`
	AppId            string `json:"appId"`
	ItemId           string `json:"itemId"`
	DisplayName      string `json:"displayName"`
	InstallLocation  string `json:"installLocation"`
	LaunchExecutable string `json:"launchExecutable"`
	LaunchCommand    string `json:"launchCommand"`
}

// Epic Games platform definition
func EpicPlatform() (*Platform, error) {

	name := "Epic Games"
	launcher := "Epic Games Launcher"
	programID := "epic-games"
	tags := []string{"Epic Games"}

	// Get the program details
	program, err := programs.GetProgramByID(programID)
	if err != nil {
		return &Platform{}, err
	}

	available := program.Package.Available()
	installed, err := program.Package.Installed()
	if err != nil {
		return &Platform{}, err
	}

	// On Linux, may run with Proton
	useProton := program.Package.Runtime() == "proton"
	if useProton {
		tags = append(tags, "Proton")
	}

	// readCatalogCache file content and return as struct
	readCatalogCache := func(path string) (*EpicCatalogCache, error) {

		data := &EpicCatalogCache{}
		err := fs.ReadJSON(path, data)
		if err != nil {
			return data, err
		}

		return data, nil
	}

	// readInstallations file content and return as struct
	readInstallations := func(path string) ([]*EpicInstallation, error) {

		results := make([]*EpicInstallation, 0)
		file, err := os.Open(path)
		if err != nil {
			return results, err
		}

		defer file.Close()

		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)

		for lineNumber := 1; scanner.Scan(); lineNumber++ {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}

			installation := &EpicInstallation{}
			if err := json.Unmarshal([]byte(line), installation); err != nil {
				return nil, fmt.Errorf("decode installations.jsonl line %d: %w", lineNumber, err)
			}

			// The first JSONL line is a header, not an installation record
			if installation.InstallationID == "" {
				continue
			}

			results = append(results, installation)
		}

		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("read installations.jsonl: %w", err)
		}

		return results, nil
	}

	// Scan function to retrieve installed games from launcher
	scan := func(options *Options) ([]*Game, error) {

		results := []*Game{}
		libraryPath := ""

		// Skip if program not available
		if !available {
			return results, nil
		}

		// Include missing option will add games even when the launcher is missing
		includeMissing := slices.Contains(options.Preferences, "include-missing")
		if !installed && !includeMissing {
			return results, nil
		}

		// Proton runtime requires special handling for manifests path
		if useProton {
			protonPackage := program.Package.(*proton.Proton)
			libraryPath = protonPackage.RealPath("$APPDATA/Local/com.epicgames.eglv2")
		} else if cli.IsLinux() {
			libraryPath = fs.ExpandPath("$HOME/.local/share/com.epicgames.eglv2")
		} else if cli.IsMacOS() {
			libraryPath = fs.ExpandPath("$HOME/Library/Application Support/com.epicgames.eglv2")
		} else if cli.IsWindows() {
			libraryPath = fs.ExpandPath("$APPDATA/Local/com.epicgames.eglv2")
		} else {
			return results, nil
		}

		// Determine relevant files to read. Need to read both files
		installationsPath := filepath.Join(libraryPath, "installations.jsonl")
		catalogCachePath := filepath.Join(libraryPath, "cache", "prod", "catalog-cache.json")

		// Check if the catalog cache file exists
		catalogCacheExist, err := fs.FileExist(catalogCachePath)
		if err != nil {
			return results, err
		} else if !catalogCacheExist {
			return results, nil
		}

		// Read the catalog cache
		catalogCache, err := readCatalogCache(catalogCachePath)
		if err != nil {
			return results, err
		}

		// Check if the installations path file exists
		installationsExist, err := fs.FileExist(installationsPath)
		if err != nil {
			return results, err
		} else if !installationsExist {
			return results, nil
		}

		// Read the installations entries
		installations, err := readInstallations(installationsPath)
		if err != nil {
			return results, err
		}

		// Keep the newest completed record for each installation.
		latest := make(map[string]*EpicInstallation)
		for _, installation := range installations {
			if !installation.Complete ||
				installation.InstallationID == "" ||
				installation.ItemID == "" {
				continue
			}

			current, exists := latest[installation.InstallationID]
			if !exists || installation.WrittenAt > current.WrittenAt {
				latest[installation.InstallationID] = installation
			}
		}

		// Iterate though installation entries
		for _, installation := range latest {

			launchExecutable := strings.TrimSpace(installation.LaunchExecutable)
			installLocation := strings.TrimSpace(installation.Dir)

			// Proton must map the install location
			if useProton {
				protonPackage := program.Package.(*proton.Proton)
				installLocation = protonPackage.RealPath(installLocation)
			}

			// Skip when no info is detected
			if installLocation == "" ||
				installation.Namespace == "" ||
				installation.ItemID == "" ||
				installation.ArtifactID == "" ||
				launchExecutable == "" {
				continue
			}

			// Skip when game directory is not detected
			exist, err := fs.DirectoryExist(installLocation)
			if err != nil {
				return results, err
			} else if !exist {
				return results, nil
			}

			// Fill entry information
			displayName := catalogCache.Items[installation.ItemID].Item.Title
			entry := &EpicGameData{
				Namespace:        installation.Namespace,
				AppId:            installation.ArtifactID,
				ItemId:           installation.ItemID,
				DisplayName:      displayName,
				InstallLocation:  installLocation,
				LaunchExecutable: launchExecutable,
				LaunchCommand:    installation.LaunchCommand,
			}

			// Determine executable and launch options
			executable := program.Package.Executable()
			startDirectory := filepath.Dir(executable)
			launchOptions := strings.TrimSpace(fmt.Sprintf(
				"com.epicgames.launcher://apps/%s:%s:%s?action=launch&silent=true",
				entry.Namespace,
				entry.ItemId,
				entry.AppId,
			))

			arguments := program.Package.Args()
			arguments = append(arguments, launchOptions)

			// Add game to resulting list
			game := &Game{
				Reference:      fmt.Sprintf("%s:%s", programID, entry.AppId),
				Name:           entry.DisplayName,
				Description:    fmt.Sprintf("Installed via %s", launcher),
				Platform:       name,
				Launcher:       launcher,
				Program:        programID,
				StartDirectory: cli.Quote(startDirectory),
				Executable:     cli.Quote(executable),
				LaunchOptions:  strings.Join(arguments, " "),
				Tags:           tags,
			}

			results = append(results, game)
		}

		return results, nil
	}

	return &Platform{
		Name:      name,
		Launcher:  launcher,
		Program:   programID,
		Available: available,
		Installed: installed,
		Scan:      scan,
	}, nil
}

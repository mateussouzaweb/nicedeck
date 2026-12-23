package launcher

import (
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

// Custom Rockstar game data struct
type RockstarGameData struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	InstallLocation string `json:"installLocation"`
	Executable      string `json:"executable"`
}

// Rockstar Games platform definition
func RockstarPlatform() (*Platform, error) {

	name := "Rockstar Games"
	launcher := "Rockstar Games Launcher"
	programID := "rockstar-games-launcher"
	tags := []string{"Rockstar Games"}

	// On Linux, runs with Proton
	useProton := cli.IsLinux()
	if useProton {
		tags = append(tags, "Proton")
	}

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

	// Read games from know list to avoid Windows Registry reading
	rockstarExecutables := map[string]string{
		"GTA5_Enhanced.exe": "Grand Theft Auto V Enhanced",
		"GTA5.exe":          "Grand Theft Auto V Legacy",
		"RDR2.exe":          "Red Dead Redemption 2",
		"RDR.exe":           "Red Dead Redemption",
		"GTAIV.exe":         "Grand Theft Auto IV: The Complete Edition",
		"LANoire.exe":       "L.A. Noire",
		"LANoireVR.exe":     "L.A. Noire: The VR Case Files",
		"MaxPayne3.exe":     "Max Payne 3",
		"Bully.exe":         "Bully: Scholarship Edition",
		"LibertyCity.exe":   "Grand Theft Auto III - Definitive Edition",
		"ViceCity.exe":      "Grand Theft Auto: Vice City - Definitive Edition",
		"SanAndreas.exe":    "Grand Theft Auto: San Andreas - Definitive Edition",
		"gta_sa.exe":        "Grand Theft Auto: San Andreas",
		"gta-vc.exe":        "Grand Theft Auto: Vice City",
		"gta3.exe":          "Grand Theft Auto III",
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

		// Proton runtime requires special handling for library path
		if useProton {
			protonPackage := program.Package.(*proton.Proton)
			libraryPath = protonPackage.RealPath("$PROGRAMS/Rockstar Games")
		} else if cli.IsWindows() {
			libraryPath = fs.ExpandPath("$PROGRAMS/Rockstar Games")
		} else {
			return results, nil
		}

		// Check if the library directory exists
		exist, err := fs.DirectoryExist(libraryPath)
		if err != nil {
			return results, err
		} else if !exist {
			return results, nil
		}

		// Read the contents of the library directory
		entries, err := os.ReadDir(libraryPath)
		if err != nil {
			return results, err
		} else if len(entries) == 0 {
			return results, err
		}

		// Iterate through the entries and process each one
		for _, entry := range entries {

			// Accept only folders
			gamePath := filepath.Join(libraryPath, entry.Name())
			info, err := entry.Info()
			if err != nil {
				return results, err
			} else if !info.IsDir() {
				continue
			}

			// Detect if one of the executables is available in the folder
			data := &RockstarGameData{}
			for file, name := range rockstarExecutables {

				// Game is on root folder or can be in subfolder
				// $PATH/$FILE.exe || $PATH/Gameface/Binaries/Win64/$FILE.exe
				executable := filepath.Join(gamePath, file)
				exist, err := fs.FileExist(executable)
				if err != nil {
					return results, err
				} else if !exist {
					executable = filepath.Join(gamePath, "Gameface", "Binaries", "Win64", file)
					exist, err = fs.FileExist(executable)
					if err != nil {
						return results, err
					} else if !exist {
						continue
					}
				}

				// ID is generated from executable
				gameId := strings.ToLower(filepath.Base(file))
				gameId = strings.ReplaceAll(gameId, ".exe", "")

				data.Title = name
				data.ID = gameId
				data.InstallLocation = gamePath
				data.Executable = executable
				break

			}

			// Skip when not detected
			if data.ID == "" || data.Executable == "" {
				continue
			}

			// Determine executable and launch options
			executable := program.Package.Executable()
			startDirectory := filepath.Dir(executable)
			installLocation := data.InstallLocation

			// Proton must use the Windows like path
			if useProton {
				protonPackage := program.Package.(*proton.Proton)
				installLocation = protonPackage.VirtualPath(data.InstallLocation)
			}

			arguments := program.Package.Args()
			arguments = append(arguments, "-launchTitleInFolder")
			arguments = append(arguments, cli.Quote(installLocation))

			// Add game to resulting list
			game := &Game{
				Reference:      fmt.Sprintf("%s:%s", programID, data.ID),
				Name:           entry.Name(),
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

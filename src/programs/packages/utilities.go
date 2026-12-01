package packages

import (
	"github.com/mateussouzaweb/nicedeck/src/cli"
	"github.com/mateussouzaweb/nicedeck/src/packaging"
	"github.com/mateussouzaweb/nicedeck/src/packaging/linux"
	"github.com/mateussouzaweb/nicedeck/src/packaging/macos"
	"github.com/mateussouzaweb/nicedeck/src/packaging/windows"
	"github.com/mateussouzaweb/nicedeck/src/programs/github"
)

// Package for Discord
func Discord() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "com.discordapp.Discord",
		Namespace: "system",
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "discord",
		Launcher:  "/Applications/Discord.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:    "Discord.Discord",
		Launcher: "$APPDATA/Local/Discord/Update.exe",
		Arguments: &packaging.Arguments{
			Install:  []string{},
			Remove:   []string{},
			Shortcut: []string{"--processStart", "Discord.exe"},
		},
	})
}

// Package for NiceDeck
func NiceDeck() packaging.Package {
	return packaging.Best(&linux.Binary{
		AppID:     "nicedeck",
		Launcher:  "$APPLICATIONS/NiceDeck/nicedeck",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/mateussouzaweb/nicedeck",
			cli.ArchVariant(
				"nicedeck-linux-amd64", // amd64
				"nicedeck-linux-arm64", // arm64
			),
		),
	}, &macos.Application{
		AppID:     "nicedeck",
		Launcher:  "$APPLICATIONS/NiceDeck/NiceDeck.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/mateussouzaweb/nicedeck",
			"nicedeck-macos-universal.zip", // amd64 + arm64
		),
	}, &windows.Executable{
		AppID:       "NiceDeck",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$APPLICATIONS/NiceDeck/nicedeck.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/mateussouzaweb/nicedeck",
			cli.ArchVariant(
				"nicedeck-windows-amd64.exe", // amd64
				"nicedeck-windows-arm64.exe", // arm64
			),
		),
	})
}

// Package for ProtonPlus
func ProtonPlus() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "com.vysp3r.ProtonPlus",
		Namespace: "system",
		Arguments: packaging.NoArguments(),
	})
}

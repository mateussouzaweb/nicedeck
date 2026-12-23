package packages

import (
	"fmt"

	"github.com/mateussouzaweb/nicedeck/src/esde/esde"
	"github.com/mateussouzaweb/nicedeck/src/fs"
	"github.com/mateussouzaweb/nicedeck/src/packaging"
	"github.com/mateussouzaweb/nicedeck/src/packaging/linux"
	"github.com/mateussouzaweb/nicedeck/src/packaging/macos"
	"github.com/mateussouzaweb/nicedeck/src/packaging/proton"
	"github.com/mateussouzaweb/nicedeck/src/packaging/windows"
	"github.com/mateussouzaweb/nicedeck/src/programs/website"
	"github.com/mateussouzaweb/nicedeck/src/steam/steam"
)

// Package for Amazon Games
func AmazonGames() packaging.Package {
	return packaging.Best(&proton.Proton{
		AppID:       "amazon-games",
		Installer:   "$DOWNLOADS/AmazonGamesSetup.exe",
		Uninstaller: "$APPDATA/Local/Amazon Games/App/Uninstall Amazon Games.exe",
		Launcher:    "$APPDATA/Local/Amazon Games/App/Amazon Games.exe",
		Arguments:   packaging.NoArguments(),
		Source:      website.Link("https://download.amazongames.com/AmazonGamesSetup.exe"),
	}, &windows.WinGet{
		AppID:     "Amazon.Games",
		Launcher:  "$APPDATA/Local/Amazon Games/App/Amazon Games.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Blizzard Battle.net
func BattleNet() packaging.Package {
	return packaging.Best(&proton.Proton{
		AppID:       "battle-net",
		Installer:   "$DOWNLOADS/Battle.net-Setup.exe",
		Uninstaller: "$PROGRAMDATA/Battle.net/Agent/Blizzard Uninstaller.exe",
		Launcher:    "$PROGRAMS_X86/Battle.net/Battle.net.exe",
		Arguments:   packaging.NoArguments(),
		Source: website.Release(
			"https://download.battle.net/?product=bnetdesk", "",
			"https://downloader.battle.net/*os=win*version=Live",
		),
	}, &macos.Homebrew{
		AppID:     "battle-net",
		Launcher:  "/Applications/Battle.net.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:    "Blizzard.BattleNet",
		Launcher: "$PROGRAMS_X86/Battle.net/Battle.net.exe",
		Arguments: &packaging.Arguments{
			Install: []string{
				"--locale=en-US",
				fmt.Sprintf("--location=\"%s\"", fs.ExpandPath("$PROGRAMS_X86/Battle.net")),
			},
			Remove:   []string{},
			Shortcut: []string{},
		},
	})
}

// Package for EA App
func EAApp() packaging.Package {
	return packaging.Best(&proton.Proton{
		AppID:       "ea-app",
		Installer:   "$DOWNLOADS/EAappInstaller.exe",
		Uninstaller: "$DOWNLOADS/EAappInstaller.exe",
		Launcher:    "$PROGRAMS/Electronic Arts/EA Desktop/*/EA Desktop/EADesktop.exe",
		Arguments: &packaging.Arguments{
			Install:  []string{"/quiet"},
			Remove:   []string{"/uninstall", "/quiet"},
			Shortcut: []string{},
		},
		Source: website.Release(
			"https://www.ea.com/ea-app", "",
			"https:*/EAappInstaller.exe",
		),
	}, &macos.Homebrew{
		AppID:     "ea",
		Launcher:  "/Applications/EA app.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "ElectronicArts.EADesktop",
		Launcher:  "$PROGRAMS/Electronic Arts/EA Desktop/*/EA Desktop/EADesktop.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Epic Games
func EpicGames() packaging.Package {
	location := "https://launcher-public-service-prod06.ol.epicgames.com/launcher/api/installer/download"
	return packaging.Best(&linux.AppImage{
		AppID:     "epic-games",
		Launcher:  "$APPLICATIONS/Epic Games/EpicGames.AppImage",
		Arguments: packaging.NoArguments(),
		Source:    website.Link(fmt.Sprintf("%s/%s", location, "EpicGamesLauncher-x86_64.AppImage")),
	}, &proton.Proton{
		AppID:       "epic-games",
		Installer:   "$DOWNLOADS/EpicGamesLauncherSetup-x86_64.exe",
		Uninstaller: "$APPDATA/Local/Epic Games/Launcher/EpicGamesLauncherSetup.exe",
		Launcher:    "$APPDATA/Local/Epic Games/Launcher/EpicGamesLauncher.exe",
		Arguments:   packaging.NoArguments(),
		Source:      website.Link(fmt.Sprintf("%s/%s", location, "EpicGamesLauncherSetup-x86_64.exe")),
	}, &macos.Application{
		AppID:     "epic-games",
		Launcher:  "$APPLICATIONS/EpicGames/EpicGames.app",
		Arguments: packaging.NoArguments(),
		Source:    website.Link(fmt.Sprintf("%s/%s", location, "EpicGamesLauncher-arm64.dmg")),
	}, &windows.Executable{
		AppID:       "EpicGames.EpicGamesLauncher",
		Installer:   "$DOWNLOADS/EpicGamesLauncherSetup-x86_64.exe",
		Uninstaller: "$APPDATA/Local/Epic Games/Launcher/EpicGamesLauncherSetup.exe",
		Launcher:    "$APPDATA/Local/Epic Games/Launcher/EpicGamesLauncher.exe",
		Arguments:   packaging.NoArguments(),
		Source:      website.Link(fmt.Sprintf("%s/%s", location, "EpicGamesLauncherSetup-x86_64.exe")),
	})
}

// Package for ES-DE
func ESDE() packaging.Package {
	return esde.GetPackage()
}

// Package for GOG Galaxy
func GOGGalaxy() packaging.Package {
	return packaging.Best(&proton.Proton{
		AppID:       "gog-galaxy",
		Installer:   "$DOWNLOADS/GOG_Galaxy_2.0.exe",
		Uninstaller: "$PROGRAMS/GOG Galaxy/unins000.exe",
		Launcher:    "$PROGRAMS/GOG Galaxy/GalaxyClient.exe",
		Arguments: &packaging.Arguments{
			Install:  []string{"/silent"},
			Remove:   []string{"/SILENT"},
			Shortcut: []string{},
		},
		Source: website.Release(
			"https://www.gog.com/galaxy", "",
			"https:*/download/GOG_Galaxy_2.0.exe",
		),
	}, &macos.Homebrew{
		AppID:     "gog-galaxy",
		Launcher:  "/Applications/GOG Galaxy.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "GOG.Galaxy",
		Launcher:  "$PROGRAMS/GOG Galaxy/GalaxyClient.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Heroic Games Launcher
func HeroicGamesLauncher() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "com.heroicgameslauncher.hgl",
		Namespace: "system",
		Overrides: []string{
			fmt.Sprintf("--filesystem=%s", fs.ExpandPath("$GAMES")),
		},
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "heroic",
		Launcher:  "/Applications/Heroic.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "HeroicGamesLauncher.HeroicGamesLauncher",
		Launcher:  "$PROGRAMS/Heroic/Heroic.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Rockstar Games Launcher
func RockstarGamesLauncher() packaging.Package {
	return packaging.Best(&proton.Proton{
		AppID:       "rockstar-games-launcher",
		Installer:   "$DOWNLOADS/RockstarGamesLauncher.exe",
		Uninstaller: "$PROGRAMS/Rockstar Games/Launcher/uninstall.exe",
		Launcher:    "$PROGRAMS/Rockstar Games/Launcher/Launcher.exe",
		Arguments:   packaging.NoArguments(),
		Source:      website.Link("https://gamedownloads.rockstargames.com/public/installer/Rockstar-Games-Launcher.exe"),
	}, &windows.Executable{
		AppID:       "RockstarGamesLauncher",
		Installer:   "$DOWNLOADS/RockstarGamesLauncher.exe",
		Uninstaller: "$PROGRAMS/Rockstar Games/Launcher/uninstall.exe",
		Launcher:    "$PROGRAMS/Rockstar Games/Launcher/Launcher.exe",
		Arguments:   packaging.NoArguments(),
		Source:      website.Link("https://gamedownloads.rockstargames.com/public/installer/Rockstar-Games-Launcher.exe"),
	})
}

// Package for Valve Steam
func Steam() packaging.Package {
	return steam.GetPackage()
}

// Package for Ubisoft Connect
func UbisoftConnect() packaging.Package {
	return packaging.Best(&proton.Proton{
		AppID:       "ubisoft-connect",
		Installer:   "$DOWNLOADS/UbisoftConnectInstaller.exe",
		Uninstaller: "$PROGRAMS_X86/Ubisoft/Ubisoft Game Launcher/Uninstall.exe",
		Launcher:    "$PROGRAMS_X86/Ubisoft/Ubisoft Game Launcher/UbisoftConnect.exe",
		Arguments: &packaging.Arguments{
			Install:  []string{"/S"},
			Remove:   []string{},
			Shortcut: []string{},
		},
		Source: website.Link("https://static3.cdn.ubi.com/orbit/launcher_installer/UbisoftConnectInstaller.exe"),
	}, &windows.WinGet{
		AppID:     "Ubisoft.Connect",
		Launcher:  "$PROGRAMS_X86/Ubisoft/Ubisoft Game Launcher/UbisoftConnect.exe",
		Arguments: packaging.NoArguments(),
	})
}

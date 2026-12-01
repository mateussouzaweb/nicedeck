package packages

import (
	"github.com/mateussouzaweb/nicedeck/src/packaging"
	"github.com/mateussouzaweb/nicedeck/src/packaging/linux"
	"github.com/mateussouzaweb/nicedeck/src/packaging/macos"
	"github.com/mateussouzaweb/nicedeck/src/packaging/windows"
)

// Package for Brave Browser
func BraveBrowser() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "com.brave.Browser",
		Namespace: "system",
		Overrides: []string{"--filesystem=/run/udev:ro"},
		Arguments: packaging.NoArguments(),
	}, &linux.Binary{
		AppID:     "brave-browser",
		Launcher:  "/usr/bin/brave-browser",
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "brave-browser",
		Launcher:  "/Applications/Brave Browser.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "Brave.Brave",
		Launcher:  "$APPDATA/Local/BraveSoftware/Brave-Browser/Application/brave.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Firefox
func Firefox() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "org.mozilla.firefox",
		Namespace: "system",
		Overrides: []string{"--filesystem=/run/udev:ro"},
		Arguments: packaging.NoArguments(),
	}, &linux.Binary{
		AppID:     "firefox",
		Launcher:  "/usr/bin/firefox",
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "firefox",
		Launcher:  "/Applications/Firefox.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "Mozilla.Firefox",
		Launcher:  "$PROGRAMS/Mozilla Firefox/firefox.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Google Chrome
func GoogleChrome() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "com.google.Chrome",
		Namespace: "system",
		Overrides: []string{"--filesystem=/run/udev:ro"},
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "google-chrome",
		Launcher:  "/Applications/Google Chrome.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "Google.Chrome",
		Launcher:  "$PROGRAMS/Google/Chrome/Application/chrome.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Microsoft Edge
func MicrosoftEdge() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "com.microsoft.Edge",
		Namespace: "system",
		Overrides: []string{"--filesystem=/run/udev:ro"},
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "microsoft-edge",
		Launcher:  "/Applications/Microsoft Edge.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "Microsoft.Edge",
		Launcher:  "$PROGRAMS_X86/Microsoft/Edge/Application/msedge.exe",
		Arguments: packaging.NoArguments(),
	})
}

package packages

import (
	"github.com/mateussouzaweb/nicedeck/src/packaging"
	"github.com/mateussouzaweb/nicedeck/src/packaging/linux"
	"github.com/mateussouzaweb/nicedeck/src/packaging/macos"
	"github.com/mateussouzaweb/nicedeck/src/packaging/windows"
)

// WrapperFactory
type WrapperFactory func() *packaging.Program

// Package for Chiaki-NG
func ChiakiNG() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "io.github.streetpea.Chiaki4deck",
		Namespace: "system",
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "streetpea/streetpea/chiaki-ng",
		Launcher:  "/Applications/chiaki-ng.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "StreetPea.chiaki-ng",
		Launcher:  "$PROGRAMS/chiaki-ng/chiaki.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for GeForce NOW
func GeForceNow(newWrapper WrapperFactory) packaging.Package {
	return packaging.Best(&linux.Web{
		AppID:   "geforce-now",
		URL:     "https://play.geforcenow.com",
		Wrapper: newWrapper(),
		Arguments: &packaging.Arguments{
			Install: []string{},
			Remove:  []string{},
			Shortcut: []string{
				"--window-size=1024,640",
				"--force-device-scale-factor=1.25",
				"--device-scale-factor=1.25",
			},
		},
	}, &macos.Homebrew{
		AppID:     "nvidia-geforce-now",
		Launcher:  "/Applications/GeForceNOW.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "Nvidia.GeForceNow",
		Launcher:  "$APPDATA/Local/NVIDIA Corporation/GeForceNOW/CEF/GeForceNOW.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Moonlight Game Streaming
func MoonlightGameStreaming() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "com.moonlight_stream.Moonlight",
		Namespace: "system",
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "moonlight",
		Launcher:  "/Applications/Moonlight.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "MoonlightGameStreamingProject.Moonlight",
		Launcher:  "$PROGRAMS/Moonlight Game Streaming/Moonlight.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Steam Link
func SteamLink() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "com.valvesoftware.SteamLink",
		Namespace: "system",
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "steam-link",
		Launcher:  "/Applications/Steam Link.app",
		Arguments: packaging.NoArguments(),
	}, &windows.WinGet{
		AppID:     "Valve.SteamLink",
		Launcher:  "$PROGRAMS_X86/Steam Link/SteamLink.exe",
		Arguments: packaging.NoArguments(),
	})
}

// Package for Xbox Cloud Gaming
func XboxCloudGaming(newWrapper WrapperFactory) packaging.Package {
	return packaging.Best(&linux.Web{
		AppID:   "xbox-cloud-gaming",
		URL:     "https://www.xbox.com/play",
		Wrapper: newWrapper(),
		Arguments: &packaging.Arguments{
			Install: []string{},
			Remove:  []string{},
			Shortcut: []string{
				"--window-size=1024,640",
				"--force-device-scale-factor=1.25",
				"--device-scale-factor=1.25",
			},
		},
	}, &macos.Web{
		AppID:     "xbox-cloud-gaming",
		URL:       "https://www.xbox.com/play",
		Wrapper:   newWrapper(),
		Arguments: packaging.NoArguments(),
	}, &windows.Web{
		AppID:     "xbox-cloud-gaming",
		URL:       "https://www.xbox.com/play",
		Wrapper:   newWrapper(),
		Arguments: packaging.NoArguments(),
	})
}

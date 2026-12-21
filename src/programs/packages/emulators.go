package packages

import (
	"github.com/mateussouzaweb/nicedeck/src/cli"
	"github.com/mateussouzaweb/nicedeck/src/packaging"
	"github.com/mateussouzaweb/nicedeck/src/packaging/linux"
	"github.com/mateussouzaweb/nicedeck/src/packaging/macos"
	"github.com/mateussouzaweb/nicedeck/src/packaging/windows"
	"github.com/mateussouzaweb/nicedeck/src/programs/forgejo"
	"github.com/mateussouzaweb/nicedeck/src/programs/github"
	"github.com/mateussouzaweb/nicedeck/src/programs/website"
)

// Package for Azahar
func Azahar() packaging.Package {
	return packaging.Best(&linux.AppImage{
		AppID:     "azahar",
		Launcher:  "$EMULATORS/Azahar/azahar.AppImage",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/azahar-emu/azahar",
			cli.ArchVariant(
				"azahar.AppImage", // amd64
				"azahar.AppImage", // arm64 (WIP)
			),
		),
	}, &macos.Application{
		AppID:     "azahar",
		Launcher:  "$EMULATORS/Azahar/Azahar.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/azahar-emu/azahar",
			cli.ArchVariant(
				"azahar-*-macos-x86_64.zip", // amd64
				"azahar-*-macos-arm64.zip",  // arm64
			),
		),
	}, &windows.Executable{
		AppID:       "Azahar",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Azahar/azahar.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/azahar-emu/azahar",
			cli.ArchVariant(
				"azahar-*-windows-msvc.zip", // amd64
				"azahar-*-windows-msvc.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for Cemu
func Cemu() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "info.cemu.Cemu",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "cemu",
		Launcher:  "$EMULATORS/Cemu/Cemu.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/cemu-project/Cemu",
			cli.ArchVariant(
				"cemu-*-macos-*-x64.dmg", // amd64
				"cemu-*-macos-*-x64.dmg", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "Cemu",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Cemu/Cemu.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/cemu-project/Cemu",
			cli.ArchVariant(
				"cemu-*-windows-x64.zip", // amd64
				"cemu-*-windows-x64.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for Dolphin
func Dolphin() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "org.DolphinEmu.dolphin-emu",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "dolphin",
		Launcher:  "$EMULATORS/Dolphin/Dolphin.app",
		Arguments: packaging.NoArguments(),
		Source: website.Link(
			"https://dl.dolphin-emu.org/releases/2606a/dolphin-2606a-universal.dmg", // amd64 + arm64
		),
	}, &windows.Executable{
		AppID:       "Dolphin",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Dolphin/Dolphin.exe",
		Arguments:   packaging.NoArguments(),
		Source: website.Link(cli.ArchVariant(
			"https://dl.dolphin-emu.org/releases/2606a/dolphin-2606a-x64.7z",   // amd64
			"https://dl.dolphin-emu.org/releases/2606a/dolphin-2606a-arm64.7z", // arm64
		)),
	})
}

// Package for DuckStation
func DuckStation() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "org.duckstation.DuckStation",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "duckstation",
		Launcher:  "$EMULATORS/DuckStation/DuckStation.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/stenzek/duckstation",
			cli.ArchVariant(
				"duckstation-mac-release.zip", // amd64
				"duckstation-mac-release.zip", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "DuckStation",
		Installer:   "",
		Uninstaller: "",
		Launcher: cli.ArchVariant(
			"$EMULATORS/DuckStation/duckstation-qt-x64-ReleaseLTCG.exe",   // amd64
			"$EMULATORS/DuckStation/duckstation-qt-ARM64-ReleaseLTCG.exe", // arm64
		),
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/stenzek/duckstation",
			cli.ArchVariant(
				"duckstation-windows-x64-release.zip",   // amd64
				"duckstation-windows-arm64-release.zip", // arm64
			),
		),
	})
}

// Package for Eden
func Eden() packaging.Package {
	return packaging.Best(&linux.AppImage{
		AppID:     "eden",
		Launcher:  "$EMULATORS/Eden/Eden.AppImage",
		Arguments: packaging.NoArguments(),
		Source: forgejo.Release(
			"https://git.eden-emu.dev",
			"eden-emu/eden",
			cli.ArchVariant(
				"Eden-Linux-*-amd64-gcc-standard.AppImage",   // amd64
				"Eden-Linux-*-aarch64-gcc-standard.AppImage", // arm64
			),
		),
	}, &macos.Application{
		AppID:     "eden",
		Launcher:  "$EMULATORS/Eden/Eden.app",
		Arguments: packaging.NoArguments(),
		Source: forgejo.Release(
			"https://git.eden-emu.dev",
			"eden-emu/eden",
			cli.ArchVariant(
				"Eden-macOS-*.tar.gz", // amd64 (WIP)
				"Eden-macOS-*.tar.gz", // arm64
			),
		),
	}, &windows.Executable{
		AppID:       "Eden",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Eden/eden.exe",
		Arguments:   packaging.NoArguments(),
		Source: forgejo.Release(
			"https://git.eden-emu.dev",
			"eden-emu/eden",
			cli.ArchVariant(
				"Eden-Windows-*-amd64-msvc-standard.zip", // amd64
				"Eden-Windows-*-arm64-msvc-standard.zip", // arm64
			),
		),
	})
}

// Package for Flycast
func Flycast() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "org.flycast.Flycast",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "flycast",
		Launcher:  "$EMULATORS/Flycast/Flycast.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/flyinghead/flycast",
			cli.ArchVariant(
				"flycast-macOS-*.zip", // amd64
				"flycast-macOS-*.zip", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "Flycast",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Flycast/flycast.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/flyinghead/flycast",
			cli.ArchVariant(
				"flycast-win64-*.zip", // amd64
				"flycast-win64-*.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for Gopher64
func Gopher64() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "io.github.gopher64.gopher64",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Homebrew{
		AppID:     "gopher64",
		Launcher:  "/Applications/Gopher64.app",
		Arguments: packaging.NoArguments(),
	}, &windows.Executable{
		AppID:       "Gopher64",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Gopher64/gopher64.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/gopher64/gopher64",
			cli.ArchVariant(
				"gopher64-windows-x86_64.exe",  // amd64
				"gopher64-windows-aarch64.exe", // arm64
			),
		),
	})
}

// Package for KytyPS5
func KytyPS5() packaging.Package {
	return packaging.Best(&linux.Binary{
		AppID:     "kytyps5",
		Launcher:  "$EMULATORS/KytyPS5/kyty_launcher",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/KytyPS5/KytyPS5",
			cli.ArchVariant(
				"KytyPS5-*-Linux-x86_64.tar.gz", // amd64
				"KytyPS5-*-Linux-x86_64.tar.gz", // arm64 (WIP)
			),
		),
	}, &macos.Application{
		AppID:     "kytyps5",
		Launcher:  "$EMULATORS/KytyPS5/KytyPS5.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/KytyPS5/KytyPS5",
			cli.ArchVariant(
				"KytyPS5-*-macOS-x86_64", // amd64
				"KytyPS5-*-macOS-x86_64", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "KytyPS5",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/KytyPS5/kyty_launcher.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/KytyPS5/KytyPS5",
			cli.ArchVariant(
				"KytyPS5-*-Windows-x64.zip", // amd64
				"KytyPS5-*-Windows-x64.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for Lichii
func Lichii() packaging.Package {
	return packaging.Best(&linux.AppImage{
		AppID:     "lichii",
		Launcher:  "$EMULATORS/Lichii/Lichii.AppImage",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"zortos293/Lichii",
			cli.ArchVariant(
				"lichii-linux-x86_64-pgo.AppImage", // amd64
				"lichii-linux-aarch64.AppImage",    // arm64
			),
		),
	}, &macos.Application{
		AppID:     "lichii",
		Launcher:  "$EMULATORS/Lichii/lichii.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"zortos293/Lichii",
			cli.ArchVariant(
				"lichii-macos-arm64.zip", // amd64 (WIP)
				"lichii-macos-arm64.zip", // arm64
			),
		),
	}, &windows.Executable{
		AppID:       "Lichii",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Lichii/lichii.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"zortos293/Lichii",
			cli.ArchVariant(
				"lichii-windows-x86_64-pgo.zip", // amd64
				"lichii-windows-x86_64-pgo.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for MelonDS
func MelonDS() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "net.kuribo64.melonDS",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "melonds",
		Launcher:  "$EMULATORS/MelonDS/melonDS.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/melonDS-emu/melonDS",
			"macOS-universal.zip", // amd64 + arm64
		),
	}, &windows.Executable{
		AppID:       "MelonDS",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/MelonDS/melonDS.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/melonDS-emu/melonDS",
			cli.ArchVariant(
				"melonDS-windows-x86_64.zip", // amd64
				"melonDS-windows-x86_64.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for mGBA
func MGBA() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "io.mgba.mGBA",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "mgba",
		Launcher:  "$EMULATORS/MGBA/mGBA.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/mgba-emu/mgba",
			cli.ArchVariant(
				"mGBA-*-macos.dmg", // amd64
				"mGBA-*-macos.dmg", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "MGBA",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/MGBA/mGBA.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/mgba-emu/mgba",
			cli.ArchVariant(
				"mGBA-*-win64.7z", // amd64
				"mGBA-*-win64.7z", // arm64 (WIP)
			),
		),
	})
}

// Package for PCSX2
func PCSX2() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "net.pcsx2.PCSX2",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "pcsx2",
		Launcher:  "$EMULATORS/PCSX2/PCSX2.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/PCSX2/pcsx2",
			cli.ArchVariant(
				"pcsx2-*-macos-Qt.tar.xz", // amd64
				"pcsx2-*-macos-Qt.tar.xz", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "PCSX2",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/PCSX2/pcsx2-qt.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/PCSX2/pcsx2",
			cli.ArchVariant(
				"pcsx2-*-windows-x64-Qt.7z", // amd64
				"pcsx2-*-windows-x64-Qt.7z", // arm64 (WIP)
			),
		),
	})
}

// Package for PPSSPP
func PPSSPP() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "org.ppsspp.PPSSPP",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "ppsspp",
		Launcher:  "$EMULATORS/PPSSPP/PPSSPPSDL.app",
		Arguments: packaging.NoArguments(),
		Source: website.Release(
			"https://www.ppsspp.org/download/", "",
			cli.ArchVariant(
				"https://www.ppsspp.org/files/*/PPSSPP_macOS.dmg", // amd64
				"https://www.ppsspp.org/files/*/PPSSPP_macOS.dmg", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "PPSSPP",
		Installer:   "",
		Uninstaller: "",
		Launcher: cli.ArchVariant(
			"$EMULATORS/PPSSPP/PPSSPPWindows64.exe",    // amd64
			"$EMULATORS/PPSSPP/PPSSPPWindowsARM64.exe", // arm64
		),
		Arguments: packaging.NoArguments(),
		Source: website.Release(
			"https://www.ppsspp.org/download/", "",
			cli.ArchVariant(
				"https://www.ppsspp.org/files/*/ppsspp_win.zip",         // amd64
				"https://www.ppsspp.org/files/*/PPSSPPWindowsARM64.zip", // arm64
			),
		),
	})
}

// Package for Redream
func Redream() packaging.Package {
	return packaging.Best(&linux.Binary{
		AppID:     "redream",
		Launcher:  "$EMULATORS/Redream/redream",
		Arguments: packaging.NoArguments(),
		Source: website.Release(
			"https://redream.io/download",
			"https://redream.io/",
			cli.ArchVariant(
				"download/redream.x86_64-linux-v*-*-*.tar.gz", // amd64
				"download/redream.x86_64-linux-v*-*-*.tar.gz", // arm64 (WIP)
			),
		),
	}, &macos.Application{
		AppID:     "redream",
		Launcher:  "$EMULATORS/Redream/redream.app",
		Arguments: packaging.NoArguments(),
		Source: website.Release(
			"https://redream.io/download",
			"https://redream.io/",
			"download/redream.universal-mac-v*-*-*.tar.gz", // amd64 + arm64
		),
	}, &windows.Executable{
		AppID:       "Redream",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Redream/redream.exe",
		Arguments:   packaging.NoArguments(),
		Source: website.Release(
			"https://redream.io/download",
			"https://redream.io/",
			cli.ArchVariant(
				"download/redream.x86_64-windows-v*-*-*.zip", // amd64
				"download/redream.x86_64-windows-v*-*-*.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for RPCS3
func RPCS3() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "net.rpcs3.RPCS3",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "rpcs3",
		Launcher:  "$EMULATORS/RPCS3/RPCS3.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			cli.ArchVariant(
				"https://github.com/RPCS3/rpcs3-binaries-mac",       // amd64
				"https://github.com/RPCS3/rpcs3-binaries-mac-arm64", // arm64
			),
			cli.ArchVariant(
				"rpcs3-*_macos.7z",       // amd64
				"rpcs3-*_macos_arm64.7z", // arm64
			),
		),
	}, &windows.Executable{
		AppID:       "RPCS3",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/RPCS3/rpcs3.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/RPCS3/rpcs3-binaries-win",
			cli.ArchVariant(
				"rpcs3-*_win64.7z", // amd64
				"rpcs3-*_win64.7z", // arm64 (WIP)
			),
		),
	})
}

// Package for Ryujinx
func Ryujinx() packaging.Package {
	return packaging.Best(&linux.AppImage{
		AppID:     "ryujinx",
		Launcher:  "$EMULATORS/Ryujinx/Ryujinx.AppImage",
		Arguments: packaging.NoArguments(),
		Source: forgejo.Release(
			"https://git.ryujinx.app", "projects/Ryubing",
			cli.ArchVariant(
				"ryujinx-*-x64.AppImage",   // amd64
				"ryujinx-*-arm64.AppImage", // arm64
			),
		),
	}, &macos.Application{
		AppID:     "ryujinx",
		Launcher:  "$EMULATORS/Ryujinx/Ryujinx.app",
		Arguments: packaging.NoArguments(),
		Source: forgejo.Release(
			"https://git.ryujinx.app", "projects/Ryubing",
			"ryujinx-*-macos_universal.app.tar.gz", // amd64 + arm64
		),
	}, &windows.Executable{
		AppID:       "Ryujinx",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Ryujinx/Ryujinx.exe",
		Arguments:   packaging.NoArguments(),
		Source: forgejo.Release(
			"https://git.ryujinx.app", "projects/Ryubing",
			cli.ArchVariant(
				"ryujinx-*-win_x64.zip", // amd64
				"ryujinx-*-win_x64.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for ShadPS4
func ShadPS4() packaging.Package {
	return packaging.Best(&linux.AppImage{
		AppID:     "net.shadps4.shadPS4",
		Launcher:  "$EMULATORS/ShadPS4/shadPS4QtLauncher-qt.AppImage",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/shadps4-emu/shadps4-qtlauncher",
			cli.ArchVariant(
				"shadPS4QtLauncher-linux-qt-*.zip", // amd64
				"shadPS4QtLauncher-linux-qt-*.zip", // arm64 (WIP)
			),
		),
	}, &macos.Application{
		AppID:     "shadps4",
		Launcher:  "$EMULATORS/ShadPS4/shadPS4QtLauncher.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/shadps4-emu/shadps4-qtlauncher",
			cli.ArchVariant(
				"shadPS4QtLauncher-macos-qt-*.zip", // amd64
				"shadPS4QtLauncher-macos-qt-*.zip", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "ShadPS4",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/ShadPS4/shadPS4QtLauncher.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/shadps4-emu/shadps4-qtlauncher",
			cli.ArchVariant(
				"shadPS4QtLauncher-win64-qt-*.zip", // amd64
				"shadPS4QtLauncher-win64-qt-*.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for SharpEmu
func SharpEmu() packaging.Package {
	return packaging.Best(&linux.Binary{
		AppID:     "sharpemu",
		Launcher:  "$EMULATORS/SharpEmu/SharpEmu",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/sharpemu/sharpemu",
			cli.ArchVariant(
				"sharpemu-*-linux-x64.tar.gz", // amd64
				"sharpemu-*-linux-x64.tar.gz", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "SharpEmu",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/SharpEmu/SharpEmu.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/sharpemu/sharpemu",
			cli.ArchVariant(
				"sharpemu-*-win-x64.zip", // amd64
				"sharpemu-*-win-x64.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for Vita3K
func Vita3K() packaging.Package {
	return packaging.Best(&linux.AppImage{
		AppID:     "vita3k",
		Launcher:  "$EMULATORS/Vita3K/Vita3K.AppImage",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/Vita3K/Vita3K",
			cli.ArchVariant(
				"Vita3K-x86_64.AppImage", // amd64
				"Vita3K-x86_64.AppImage", // arm64 (WIP)
			),
		),
	}, &macos.Application{
		AppID:     "vita3k",
		Launcher:  "$EMULATORS/Vita3K/Vita3K.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/Vita3K/Vita3K",
			cli.ArchVariant(
				"macos-latest.dmg", // amd64
				"macos-latest.dmg", // arm64 (WIP)
			),
		),
	}, &windows.Executable{
		AppID:       "Vita3K",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Vita3K/Vita3K.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/Vita3K/Vita3K",
			cli.ArchVariant(
				"windows-latest.zip", // amd64
				"windows-latest.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for XBased
func XBased() packaging.Package {
	return packaging.Best(&linux.AppImage{
		AppID:     "xbased",
		Launcher:  "$EMULATORS/XBased/xbased.AppImage",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/crazyriddler/xbased",
			cli.ArchVariant(
				"xbased-*-x86_64.AppImage",  // amd64
				"xbased-*-aarch64.AppImage", // arm64
			),
		),
	}, &macos.Application{
		AppID:     "xbased",
		Launcher:  "$EMULATORS/Xbased/xbased.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/crazyriddler/xbased",
			"xbased-*-macos-arm64.zip", // arm64
		),
	}, &windows.Executable{
		AppID:       "XBased",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/XBased/xbased.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/crazyriddler/xbased",
			cli.ArchVariant(
				"xbased-*-windows-x64.zip", // amd64
				"xbased-*-windows-x64.zip", // arm64 (WIP)
			),
		),
	})
}

// Package for Xemu
func Xemu() packaging.Package {
	return packaging.Best(&linux.Flatpak{
		AppID:     "app.xemu.xemu",
		Namespace: "system",
		Overrides: []string{"--filesystem=host"},
		Arguments: packaging.NoArguments(),
	}, &macos.Application{
		AppID:     "xemu",
		Launcher:  "$EMULATORS/Xemu/xemu.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/xemu-project/xemu",
			"xemu-macos-universal-release.zip", // amd64 + arm64
		),
	}, &windows.Executable{
		AppID:       "Xemu",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Xemu/xemu.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/xemu-project/xemu",
			cli.ArchVariant(
				"xemu-win-x86_64-release.zip",  // amd64
				"xemu-win-aarch64-release.zip", // arm64
			),
		),
	})
}

// Package for Xenia
func Xenia() packaging.Package {
	return packaging.Best(&linux.AppImage{
		AppID:     "xenia",
		Launcher:  "$EMULATORS/Xenia/xenia_edge.AppImage",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/has207/xenia-edge",
			cli.ArchVariant(
				"xenia_edge_linux.AppImage", // amd64
				"xenia_edge_linux.AppImage", // arm64 (WIP)
			),
		),
	}, &macos.Application{
		AppID:     "xenia",
		Launcher:  "$EMULATORS/Xenia/Xenia-edge.app",
		Arguments: packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/has207/xenia-edge",
			"xenia_edge_macos.dmg", // amd64 + arm64
		),
	}, &windows.Executable{
		AppID:       "Xenia",
		Installer:   "",
		Uninstaller: "",
		Launcher:    "$EMULATORS/Xenia/xenia_edge.exe",
		Arguments:   packaging.NoArguments(),
		Source: github.Release(
			"https://github.com/has207/xenia-edge",
			cli.ArchVariant(
				"xenia_edge_windows.zip", // amd64
				"xenia_edge_windows.zip", // arm64 (WIP)
			),
		),
	})
}

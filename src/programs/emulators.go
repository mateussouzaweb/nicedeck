package programs

import (
	"github.com/mateussouzaweb/nicedeck/src/packaging"
	"github.com/mateussouzaweb/nicedeck/src/programs/assets"
	"github.com/mateussouzaweb/nicedeck/src/programs/packages"
)

// Installer for Azahar
func Azahar() *packaging.Program {
	return &packaging.Program{
		ID:          "azahar",
		Name:        "Azahar",
		Description: "Emulator for Nintendo 3DS",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Azahar", "$ROMS/3DS", "$BIOS/3DS"},
		Website:     "https://azahar-emu.org",
		IconURL:     assets.Icon("5f35c349bea2a27d9759fac65580a098.png"),
		LogoURL:     assets.Logo("549c5a7673e36671a74ffba405036141.png"),
		CoverURL:    assets.Cover("4ff70a1c13ee2cf27853c7ae06425bc4.png"),
		BannerURL:   assets.Banner("1f4181a701cdfb56675cc7c7f766d60d.png"),
		HeroURL:     assets.Hero("bc6f714aa3dfeef9320a838b79515c2d.png"),
		Package:     packages.Azahar(),
	}
}

// Installer for Cemu
func Cemu() *packaging.Program {
	return &packaging.Program{
		ID:          "cemu",
		Name:        "Cemu",
		Description: "Emulator for Nintendo Wii U",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Cemu", "$ROMS/WIIU", "$BIOS/WIIU"},
		Website:     "https://cemu.info",
		IconURL:     assets.Icon("2c790f933dcb0c7a747741780c6b435d.png"),
		LogoURL:     assets.Logo("c7a9f13a6c0940277d46706c7ca32601.png"),
		CoverURL:    assets.Cover("9454c84816d82ed1092f2fe2919a3a8e.png"),
		BannerURL:   assets.Banner("86fb4d9e1de18ebdb6fc534de828d605.png"),
		HeroURL:     assets.Hero("d5da28d4865fb92720359db84e0dd0dd.png"),
		Package:     packages.Cemu(),
	}
}

// Installer for Dolphin
func Dolphin() *packaging.Program {
	return &packaging.Program{
		ID:          "dolphin",
		Name:        "Dolphin Emulator",
		Description: "Emulator for Nintendo GameCube and Nintendo Wii",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Dolphin", "$ROMS/GC", "$BIOS/GC", "$ROMS/WII", "$BIOS/WII"},
		Website:     "https://dolphin-emu.org",
		IconURL:     assets.Icon("52ec3baefcf93a558d994e1bcd3b5c3d.png"),
		LogoURL:     assets.Logo("5b5bbd3170c560829391c3db7265ee9b.png"),
		CoverURL:    assets.Cover("8a07e4382e18e3b9f5d2713aeaefc29b.png"),
		BannerURL:   assets.Banner("cbec7ddbb30e261abd365bf9f814647d.png"),
		HeroURL:     assets.Hero("c24f9ae141fa02c7fa1deea7e1149557.png"),
		Package:     packages.Dolphin(),
	}
}

// Installer for DuckStation
func DuckStation() *packaging.Program {
	return &packaging.Program{
		ID:          "duckstation",
		Name:        "DuckStation",
		Description: "Emulator for Sony Playtation 1",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/DuckStation", "$ROMS/PS1", "$BIOS/PS1"},
		Website:     "https://www.duckstation.org",
		IconURL:     assets.Icon("f985f43b4ba330d5282dfd9be8003e62.png"),
		LogoURL:     assets.Logo("96a0d70498272acfee21d3dbae846113.png"),
		CoverURL:    assets.Cover("1f7c9b9e37afcbd79ebff19b17837cad.png"),
		BannerURL:   assets.Banner("9c94e659c62b84bf7b39c599b61bc7d3.png"),
		HeroURL:     assets.Hero("127f12c937b4baf0a8922eb1384391cf.png"),
		Package:     packages.DuckStation(),
	}
}

// Installer for Eden
func Eden() *packaging.Program {
	return &packaging.Program{
		ID:          "eden",
		Name:        "Eden Emulator",
		Description: "Emulator for Nintendo Switch",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Eden", "$ROMS/NS1", "$BIOS/NS1"},
		Website:     "https://eden-emu.dev",
		IconURL:     assets.Icon("2080d47c88a0816da0a7e58e0cd7ad50.png"),
		LogoURL:     assets.Logo("6c0edd40bc18715488dd4ed8abb93a60.png"),
		CoverURL:    assets.Cover("174b4233c093b0bf83e7c6fca65fae2a.png"),
		BannerURL:   assets.Banner("f0ba96a506d7109bd0ec7c26bc957911.png"),
		HeroURL:     assets.Hero("a960ee65d36125cfe5f126bd326ff75b.png"),
		Package:     packages.Eden(),
	}
}

// Installer for Flycast
func Flycast() *packaging.Program {
	return &packaging.Program{
		ID:          "flycast",
		Name:        "Flycast",
		Description: "Emulator for Sega Dreamcast",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Flycast", "$ROMS/DC", "$BIOS/DC"},
		Website:     "https://github.com/flyinghead/flycast",
		IconURL:     assets.Icon("858a2be748405d1cf063e97622abc791.png"),
		LogoURL:     assets.Logo("b9b0c8b6beb69bd0c5a213b9422459ce.png"),
		CoverURL:    assets.Cover("51cf6e65f8242f989f354bf9dfe5a019.png"),
		BannerURL:   assets.Banner("46b3feb0521b4d823847ebbd4dd58ea6.png"),
		HeroURL:     assets.Hero("c24f9ae141fa02c7fa1deea7e1149557.png"),
		Package:     packages.Flycast(),
	}
}

// Installer for Gopher64
func Gopher64() *packaging.Program {
	return &packaging.Program{
		ID:          "gopher64",
		Name:        "Gopher64",
		Description: "Emulator for Nintendo 64",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Gopher64", "$ROMS/N64", "$BIOS/N64"},
		Website:     "https://github.com/gopher64/gopher64",
		IconURL:     assets.Icon("8d4eadd3ef860106996a64d85b86bf8f.png"),
		LogoURL:     assets.Logo("9ccc9d3060d556f4b01af55fa0fa6c86.png"),
		CoverURL:    assets.Cover("cbe8e5c0c6637bfd35ef7e118d8b503c.png"),
		BannerURL:   assets.Banner("924a62b56da4bc854f1857a7bddc9316.png"),
		HeroURL:     assets.Hero("24fb80299cb67e57544daa5d9b522de0.png"),
		Package:     packages.Gopher64(),
	}
}

// Installer for KytyPS5
func KytyPS5() *packaging.Program {
	return &packaging.Program{
		ID:          "kytyps5",
		Name:        "KytyPS5",
		Description: "Emulator for Sony PlayStation 5",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/KytyPS5", "$ROMS/PS5", "$BIOS/PS5"},
		Website:     "https://github.com/KytyPS5/KytyPS5",
		IconURL:     assets.Icon("05e19f8bd5952b031d5339db607d22ef.png"),
		LogoURL:     assets.Logo("4e305a9596530a45a64e8d222ae4674b.png"),
		CoverURL:    assets.Cover("941161fc1f7c173b059892d7158bcea1.png"),
		BannerURL:   assets.Banner("1ca067c39a90c86c77e307b7e976e4ff.png"),
		HeroURL:     assets.Hero("c1cc2f878ebfe58af0fba91d72db7cb1.png"),
		Package:     packages.KytyPS5(),
	}
}

// Installer for Lichii
func Lichii() *packaging.Program {
	return &packaging.Program{
		ID:          "lichii",
		Name:        "Lichii",
		Description: "Emulator for Nintendo Switch 2 and Nintendo Switch",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Lichii", "$ROMS/NS2", "$BIOS/NS2"},
		Website:     "https://github.com/zortos293/Lichii",
		IconURL:     assets.Icon("19ab4cf7060febe48a1f4f8cc0c3add2.png"),
		LogoURL:     assets.Logo("b89e0e4cab020f542fbd0d270bb32cfa.png"),
		CoverURL:    assets.Cover("b876e66dceb26e6df5ad3013e6be7836.png"),
		BannerURL:   assets.Banner("e2ae3b37c1a42aec154b604e009a56f6.png"),
		HeroURL:     assets.Hero("0130b637d8377505bebd3ab1da33089a.png"),
		Package:     packages.Lichii(),
	}
}

// Installer for MelonDS
func MelonDS() *packaging.Program {
	return &packaging.Program{
		ID:          "melonds",
		Name:        "MelonDS",
		Description: "Emulator for Nintendo DS",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/MelonDS", "$ROMS/NDS", "$BIOS/NDS"},
		Website:     "https://melonds.kuribo64.net",
		IconURL:     assets.Icon("8ad297da4fc2cc28dfa3c0cb7df8ae63.png"),
		LogoURL:     assets.Logo("173f798d1316395cce2c8ecf98aed4d5.png"),
		CoverURL:    assets.Cover("3b397c602f7c9226cbcb907b3d5e7d5e.png"),
		BannerURL:   assets.Banner("0ec19bac435cd0ab3fcd2160491b0c7b.png"),
		HeroURL:     assets.Hero("c24f9ae141fa02c7fa1deea7e1149557.png"),
		Package:     packages.MelonDS(),
	}
}

// Installer for mGBA
func MGBA() *packaging.Program {
	return &packaging.Program{
		ID:          "mgba",
		Name:        "MGBA",
		Description: "Emulator for Nintendo Game Boy Advance",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/MGBA", "$ROMS/GBA", "$BIOS/GBA"},
		Website:     "https://mgba.io",
		IconURL:     assets.Icon("7d5fe9a6097c89cda3ce6a5b1de4dd15.png"),
		LogoURL:     assets.Logo("e262b1f197f1a9cca59e0868f1e5c94b.png"),
		CoverURL:    assets.Cover("d280a227a8ef77d87a5d18037c52776a.png"),
		BannerURL:   assets.Banner("7088b9d5b6a444224cf6380dcfe61554.png"),
		HeroURL:     assets.Hero("d470133ccf31f9bfdc1dcb45a30c73b1.png"),
		Package:     packages.MGBA(),
	}
}

// Installer for PCSX2
func PCSX2() *packaging.Program {
	return &packaging.Program{
		ID:          "pcsx2",
		Name:        "PCSX2",
		Description: "Emulator for Sony PlayStation 2",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/PCSX2", "$ROMS/PS2", "$BIOS/PS2"},
		Website:     "https://pcsx2.net",
		IconURL:     assets.Icon("22ec872ee633043cc5aece5adb261367.png"),
		LogoURL:     assets.Logo("7123c9e46f34491cf4f8eb1a813d8f6e.png"),
		CoverURL:    assets.Cover("3123b87d2cede1c04e380a71701ddfe8.png"),
		BannerURL:   assets.Banner("f3a71cf60765edd14269d28819d15327.png"),
		HeroURL:     assets.Hero("9cc25407f209e031babdac7d3c520ccb.png"),
		Package:     packages.PCSX2(),
	}
}

// Installer for PPSSPP
func PPSSPP() *packaging.Program {
	return &packaging.Program{
		ID:          "ppsspp",
		Name:        "PPSSPP",
		Description: "Emulator for Sony PlayStation Portable",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/PPSSPP", "$ROMS/PSP", "$BIOS/PSP"},
		Website:     "https://www.ppsspp.org",
		IconURL:     assets.Icon("bf0552607a32015c010c166f9771efe9.png"),
		LogoURL:     assets.Logo("e242660df1b69b74dcc7fde711f924ff.png"),
		CoverURL:    assets.Cover("cf476046d346e8091393001a40a523dc.png"),
		BannerURL:   assets.Banner("88a52c0d85339a377918fdc1ae9dc922.png"),
		HeroURL:     assets.Hero("b51ecba56e03d4181e0006ff1e8a5355.png"),
		Package:     packages.PPSSPP(),
	}
}

// Installer for Redream
func Redream() *packaging.Program {
	return &packaging.Program{
		ID:          "redream",
		Name:        "Redream",
		Description: "Emulator for Sega Dreamcast",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Redream", "$ROMS/DC", "$BIOS/DC"},
		Website:     "https://redream.io",
		IconURL:     assets.Icon("5cc085288d7afc9d76f6aa846b7e5d5f.png"),
		LogoURL:     assets.Logo("6c11cb78b7bbb5c22d5f5271b5494381.png"),
		CoverURL:    assets.Cover("dd5fbbf85c3198ece6dcd86166c58439.png"),
		BannerURL:   assets.Banner("2e834824cdba6141dcb14688597a26fa.png"),
		HeroURL:     assets.Hero("4853deb8a06838c502fc6cb6ce91f704.png"),
		Package:     packages.Redream(),
	}
}

// Installer for RPCS3
func RPCS3() *packaging.Program {
	return &packaging.Program{
		ID:          "rpcs3",
		Name:        "RPCS3",
		Description: "Emulator for Sony PlayStation 3",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/RPCS3", "$ROMS/PS3", "$BIOS/PS3"},
		Website:     "https://rpcs3.net",
		IconURL:     assets.Icon("7f40bec3df593b31feaf13dd4a696415.png"),
		LogoURL:     assets.Logo("bffc98347ee35b3ead06728d6f073c68.png"),
		CoverURL:    assets.Cover("ace27c5277ecc8da47cd53ff5c82cb4f.png"),
		BannerURL:   assets.Banner("cddaf8b03288749c50afecad7ac3c9a4.png"),
		HeroURL:     assets.Hero("15c58997f6690dddb7c501e062a2d1ab.png"),
		Package:     packages.RPCS3(),
	}
}

// Installer for Ryujinx
func Ryujinx() *packaging.Program {
	return &packaging.Program{
		ID:          "ryujinx",
		Name:        "Ryujinx",
		Description: "Emulator for Nintendo Switch",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Ryujinx", "$ROMS/NS1", "$BIOS/NS1"},
		Website:     "https://ryujinx.app",
		IconURL:     assets.Icon("36e8ce541ad3b87a4c89c0c1d76a7e08.png"),
		LogoURL:     assets.Logo("fc6f229f34410b0ae0af5cb7df22e470.png"),
		CoverURL:    assets.Cover("1633727e16b29e084edf3da658e392d0.png"),
		BannerURL:   assets.Banner("9024d61574fcc58378aedbad631674f9.png"),
		HeroURL:     assets.Hero("573185e7a57bcdcd68d7895cf83ffe66.png"),
		Package:     packages.Ryujinx(),
	}
}

// Installer for ShadPS4
func ShadPS4() *packaging.Program {
	return &packaging.Program{
		ID:          "shadps4",
		Name:        "ShadPS4",
		Description: "Emulator for Sony PlayStation 4",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/ShadPS4", "$ROMS/PS4", "$BIOS/PS4"},
		Website:     "https://shadps4.net",
		IconURL:     assets.Icon("3c7941e8f5200be6925e75ed4063311a.png"),
		LogoURL:     assets.Logo("6c70dccf452364ce8e5a9c44c88dd6c1.png"),
		CoverURL:    assets.Cover("72251a01ac19b84c2208c2a6f18a17da.png"),
		BannerURL:   assets.Banner("21483d9d9aca5bd442f292cef7bab951.png"),
		HeroURL:     assets.Hero("cc5e9cea0a79b962c20a9231e65a06ef.jpg"),
		Package:     packages.ShadPS4(),
	}
}

// Installer for SharpEmu
func SharpEmu() *packaging.Program {
	return &packaging.Program{
		ID:          "sharpemu",
		Name:        "SharpEmu",
		Description: "Emulator for Sony PlayStation 5 and Sony PlayStation 4",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/SharpEmu", "$ROMS/PS5", "$BIOS/PS5"},
		Website:     "https://github.com/sharpemu/sharpemu",
		IconURL:     assets.Icon("039f73d434cf5cd911efe7cd04d21a2a.png"),
		LogoURL:     assets.Logo("16e03bb544fc3606c0fad3998dfeacdb.png"),
		CoverURL:    assets.Cover("e45268f2bd441ee525be549328fe3f8b.png"),
		BannerURL:   assets.Banner("ce67fcbb8867654ee86829dab81eff4f.png"),
		HeroURL:     assets.Hero("56a99a5e5416a9298d43e699d4b6c538.png"),
		Package:     packages.SharpEmu(),
	}
}

// Installer for Vita3K
func Vita3K() *packaging.Program {
	return &packaging.Program{
		ID:          "vita3k",
		Name:        "Vita3k",
		Description: "Emulator for Sony PlayStation Vita",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Vita3K", "$ROMS/PSVITA", "$BIOS/PSVITA"},
		Website:     "https://vita3k.org",
		IconURL:     assets.Icon("39f351988d304b68b3bac5bdc5cd955e.png"),
		LogoURL:     assets.Logo("654798fc20b6d08b12236106fff87920.png"),
		CoverURL:    assets.Cover("d371697094a73577074c10fb6688f2ff.png"),
		BannerURL:   assets.Banner("a1357c62042fedf5f0a71ebacfe5987d.png"),
		HeroURL:     assets.Hero("5e98be1eed79374e1edd72f4b1d838b4.png"),
		Package:     packages.Vita3K(),
	}
}

// Installer for XBased
func XBased() *packaging.Program {
	return &packaging.Program{
		ID:          "xbased",
		Name:        "XBased",
		Description: "Emulator for Microsoft Xbox",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/XBased", "$ROMS/XBOX", "$BIOS/XBOX"},
		Website:     "https://xbased-emu.com",
		IconURL:     assets.Icon("0f2c717c60f5a899ce1f436dc2058331.png"),
		LogoURL:     assets.Logo("c72ae719c89048075d53b0734bc05f6a.png"),
		CoverURL:    assets.Cover("5d9bc11e311765440babe0554960d9ed.png"),
		BannerURL:   assets.Banner("12af85e0b1fbbb4e290698d31fd612ac.png"),
		HeroURL:     assets.Hero("aae0f60bbef8a6470562c6ceac6936cb.png"),
		Package:     packages.XBased(),
	}
}

// Installer for Xemu
func Xemu() *packaging.Program {
	return &packaging.Program{
		ID:          "xemu",
		Name:        "Xemu",
		Description: "Emulator for Microsoft Xbox",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Xemu", "$ROMS/XBOX", "$BIOS/XBOX"},
		Website:     "https://xemu.app",
		IconURL:     assets.Icon("53fa398e3a888d8f115b72a55aa8c7de.png"),
		LogoURL:     assets.Logo("a42b7cddd7ebb7c1bced17bddc568d2f.png"),
		CoverURL:    assets.Cover("b6cd95d53810282d6a734fbb073e9479.png"),
		BannerURL:   assets.Banner("5b74752b25bd07933b10b2098970f990.png"),
		HeroURL:     assets.Hero("aa0994c4263018600494efceae69087a.png"),
		Package:     packages.Xemu(),
	}
}

// Installer for Xenia
func Xenia() *packaging.Program {
	return &packaging.Program{
		ID:          "xenia",
		Name:        "Xenia",
		Description: "Emulator for Microsoft Xbox 360",
		Category:    "Emulators",
		Tags:        []string{"Emulator"},
		Flags:       []string{},
		Folders:     []string{"$EMULATORS", "$STATE/Xenia", "$ROMS/X360", "$BIOS/X360"},
		Website:     "https://xenia.jp",
		IconURL:     assets.Icon("9775efcc70ff0918ad952cc9c48a511a.png"),
		LogoURL:     assets.Logo("fac05328668f599efe18e76cdb284aab.png"),
		CoverURL:    assets.Cover("e43e55468f8cfee48d517b2c49cecd08.png"),
		BannerURL:   assets.Banner("1962bcb00dc1bf1b5bcb334257ff3701.png"),
		HeroURL:     assets.Hero("2958ef004a18f50b380a87d1cfe5366d.png"),
		Package:     packages.Xenia(),
	}
}

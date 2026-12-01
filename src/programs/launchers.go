package programs

import (
	"github.com/mateussouzaweb/nicedeck/src/packaging"
	"github.com/mateussouzaweb/nicedeck/src/programs/assets"
	"github.com/mateussouzaweb/nicedeck/src/programs/packages"
)

// Installer for Amazon Games
func AmazonGames() *packaging.Program {
	return &packaging.Program{
		ID:          "amazon-games",
		Name:        "Amazon Games",
		Description: "Store and launcher for Amazon Games",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://gaming.amazon.com",
		IconURL:     assets.Icon("6329d71f868e390b04af435ba2363554.png"),
		LogoURL:     assets.Logo("91996a56621122df0d9dfc51717d4f22.png"),
		CoverURL:    assets.Cover("bc5787c3784d39729b4d950eb5143cd2.png"),
		BannerURL:   assets.Banner("110c01f002b7848d931b406b6adee66c.png"),
		HeroURL:     assets.Hero("a21e85aedf84619520f0c5e30bd55042.png"),
		Package:     packages.AmazonGames(),
	}
}

// Installer for Blizzard Battle.net
func BattleNet() *packaging.Program {
	return &packaging.Program{
		ID:          "battle-net",
		Name:        "Battle.net",
		Description: "Store and launcher for Blizzard Games",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://us.shop.battle.net/",
		IconURL:     assets.Icon("e4bd04c70ceb80c8c6d544d75d235c8a.png"),
		LogoURL:     assets.Logo("c828b4e93bd75e8f7307dbddedea6480.png"),
		CoverURL:    assets.Cover("356c41d28e278e936b46739712043616.png"),
		BannerURL:   assets.Banner("95dc580680cdd8578951011c081121c4.png"),
		HeroURL:     assets.Hero("9f319422ca17b1082ea49820353f14ab.jpg"),
		Package:     packages.BattleNet(),
	}
}

// Installer for EA App
func EAApp() *packaging.Program {
	return &packaging.Program{
		ID:          "ea-app",
		Name:        "EA App",
		Description: "Store and launcher for Electronic Arts Games",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://www.ea.com/ea-app",
		IconURL:     assets.Icon("caa3d0f8578cca5d7e5daf5d1ffd1425.png"),
		LogoURL:     assets.Logo("bd81e7bf0ad319fff0a5830a22d12550.png"),
		CoverURL:    assets.Cover("67fce8ab05c7c0a28fa66b353e813cbd.png"),
		BannerURL:   assets.Banner("f1b499e8db3046ebec712209e22f830d.png"),
		HeroURL:     assets.Hero("6458ed5e1bb03b8da47c065c2f647b26.png"),
		Package:     packages.EAApp(),
	}
}

// Installer for Epic Games
func EpicGames() *packaging.Program {
	return &packaging.Program{
		ID:          "epic-games",
		Name:        "Epic Games",
		Description: "Store and launcher for Epic Games",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://store.epicgames.com",
		IconURL:     assets.Icon("5945f39f9f61fe06bf2a8e2624462548.png"),
		LogoURL:     assets.Logo("8402e5776dfcbac2fe148bb2c35528fc.png"),
		CoverURL:    assets.Cover("67f56a2fe648cfdb82822bfdc360ef6a.png"),
		BannerURL:   assets.Banner("02d7e610ae675ae3be88626d18fa7999.png"),
		HeroURL:     assets.Hero("164fbf608021ece8933758ee2b28dd7d.png"),
		Package:     packages.EpicGames(),
	}
}

// Installer for ES-DE
func ESDE() *packaging.Program {
	return &packaging.Program{
		ID:          "es-de",
		Name:        "ES-DE",
		Description: "Frontend for browsing and launching emulated games",
		Category:    "Gaming",
		Tags:        []string{"Utilities"},
		Flags:       []string{},
		Folders:     []string{"$APPLICATIONS"},
		Website:     "https://es-de.org",
		IconURL:     assets.Icon("85ebad98d8a178be8baf16929526446e.png"),
		LogoURL:     assets.Logo("c3bb9214431dec7ca7d1ebcfeca73236.png"),
		CoverURL:    assets.Cover("21bd6ea21e43de6dc80e2bc8917f4ba3.png"),
		BannerURL:   assets.Banner("67a900732336f1ce9d0c0496352fa9ab.png"),
		HeroURL:     assets.Hero("9323f21f2098b7288267c785458548b2.png"),
		Package:     packages.ESDE(),
	}
}

// Installer for GOG Galaxy
func GOGGalaxy() *packaging.Program {
	return &packaging.Program{
		ID:          "gog-galaxy",
		Name:        "GOG Galaxy",
		Description: "Store and launcher for GOG Games",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://www.gog.com/galaxy",
		IconURL:     assets.Icon("d0f5edad9ac19abed9e235c0fe0aa59f.png"),
		LogoURL:     assets.Logo("bb3eb7da5111a89afb18524c385b4ee2.png"),
		CoverURL:    assets.Cover("c3d13ca6a5797b92dcaf18529d9d795f.png"),
		BannerURL:   assets.Banner("5f77d1e72f72a5ea4cfd99b4a21e7fdd.png"),
		HeroURL:     assets.Hero("01ccb68a74dd1edfbccbd76d86dbd51f.png"),
		Package:     packages.GOGGalaxy(),
	}
}

// Installer for Heroic Games Launcher
func HeroicGamesLauncher() *packaging.Program {
	return &packaging.Program{
		ID:          "heroic-games",
		Name:        "Heroic Games Launcher",
		Description: "Launcher for Epic Games, GOG and Prime Gaming",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://heroicgameslauncher.com",
		IconURL:     assets.Icon("ae852ba7ae75fa4c5c7d186a61fcce92.png"),
		LogoURL:     assets.Logo("6eebc030d78d41b6cbcf9067aeda9198.png"),
		CoverURL:    assets.Cover("2b1c6cedeaf9571589e3dc9d51ba20e5.png"),
		BannerURL:   assets.Banner("94e8e64cdefe77dcc168855c54f14acd.png"),
		HeroURL:     assets.Hero("bee5ca2551bf346f067a3ac16057bc40.png"),
		Package:     packages.HeroicGamesLauncher(),
	}
}

// Installer for Rockstar Games Launcher
func RockstarGamesLauncher() *packaging.Program {
	return &packaging.Program{
		ID:          "rockstar-games-launcher",
		Name:        "Rockstar Games Launcher",
		Description: "Store and launcher for Rockstar Games",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://socialclub.rockstargames.com/rockstar-games-launcher",
		IconURL:     assets.Icon("9ac02e8dee903da68d3e0dd0af2cb976.png"),
		LogoURL:     assets.Logo("72cd5befa49bb037eaccaaf9a6192cd7.png"),
		CoverURL:    assets.Cover("2bc672f0fd9c47a0e2951faadd55d235.png"),
		BannerURL:   assets.Banner("7e75c1d8e99a454eb443e86d28c979ea.png"),
		HeroURL:     assets.Hero("e14a79a0a67da822e7445954ddf3e63d.png"),
		Package:     packages.RockstarGamesLauncher(),
	}
}

// Installer for Valve Steam
func Steam() *packaging.Program {
	return &packaging.Program{
		ID:          "steam",
		Name:        "Steam",
		Description: "Store and launcher for Steam Games",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://store.steampowered.com",
		IconURL:     assets.Icon("d5510b2e793187ba82840ef35588cd10.png"),
		LogoURL:     assets.Logo("2472ed54742b7773cffc40910063839b.png"),
		CoverURL:    assets.Cover("c5174327c1975f78b7ffc788ed60b80e.png"),
		BannerURL:   assets.Banner("0e18441e60c88b9af7ebde5cdf65a23a.jpg"),
		HeroURL:     assets.Hero("63ca87b524b54b70a2bb83a5d20909c0.jpg"),
		Package:     packages.Steam(),
	}
}

// Installer for Ubisoft Connect
func UbisoftConnect() *packaging.Program {
	return &packaging.Program{
		ID:          "ubisoft-connect",
		Name:        "Ubisoft Connect",
		Description: "Store and launcher for Ubisoft Games",
		Category:    "Gaming",
		Tags:        []string{"Utilities", "Store"},
		Flags:       []string{},
		Folders:     []string{},
		Website:     "https://www.ubisoft.com/ubisoft-connect",
		IconURL:     assets.Icon("1f3435c7390fbc03bdc3621c420c7ebe.png"),
		LogoURL:     assets.Logo("021b8947656eb84e4c641506215777c8.png"),
		CoverURL:    assets.Cover("09d966b427fe08f5674b7e22a58bce8b.jpg"),
		BannerURL:   assets.Banner("5070c1f86e4885d73865919ce537fd21.png"),
		HeroURL:     assets.Hero("b1d49d65692f373bd3ae6ed4af9eda30.png"),
		Package:     packages.UbisoftConnect(),
	}
}

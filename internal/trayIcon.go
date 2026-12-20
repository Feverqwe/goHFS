//go:build darwin || windows

package internal

import (
	"goHfs/assets"
	"log"
	"strconv"

	"github.com/getlantern/systray"
	"github.com/skratchdot/open-golang/open"
)

var icon []byte

func TrayIcon(currentConfig func() (Config, error), updateConfig func(func(*Config)) error, reload func() error) {
	if icon == nil {
		data, err := assets.WWW.ReadFile("icon.ico")
		if err != nil {
			panic(err)
		}
		icon = data
	}

	onRun := func() {
		if icon != nil {
			systray.SetTemplateIcon(icon, icon)
		}
		systray.SetTooltip("GoHFS")

		mOpen := systray.AddMenuItem("Open", "Open")

		subConfig := systray.AddMenuItem("Config", "Config")
		mSetPublicPath := subConfig.AddSubMenuItem("Set public path", "Set public path")
		mSetPort := subConfig.AddSubMenuItem("Set port", "Set port")
		mSetAddress := subConfig.AddSubMenuItem("Set address", "Set address")
		mOpenProfilePath := subConfig.AddSubMenuItem("Open profile path", "Open profile path")
		mReloadConfig := subConfig.AddSubMenuItem("Reload config", "Reload config")

		mQuit := systray.AddMenuItem("Quit", "Quit")
		withConfig := func(action func(Config) error) {
			config, err := currentConfig()
			if err == nil {
				err = action(config)
			}
			if err != nil && err.Error() != "Canceled" {
				log.Println("Tray action:", err)
			}
		}

		go func() {
			for {
				select {
				case <-mQuit.ClickedCh:
					systray.Quit()
				case <-mOpen.ClickedCh:
					withConfig(func(config Config) error { return open.Run(config.GetBrowserAddress()) })
				case <-mSetPublicPath.ClickedCh:
					withConfig(func(config Config) error {
						folder, err := ShowFolderSelection("Change public path", config.Public)
						if err != nil {
							return err
						}
						return updateConfig(func(config *Config) { config.Public = folder })
					})
				case <-mSetPort.ClickedCh:
					withConfig(func(config Config) error {
						result, err := ShowEntry("Change port", "Enter port number:", strconv.Itoa(config.Port))
						if err != nil {
							return err
						}
						port, err := strconv.Atoi(result)
						if err != nil {
							return err
						}
						return updateConfig(func(config *Config) { config.Port = port })
					})
				case <-mSetAddress.ClickedCh:
					withConfig(func(config Config) error {
						address, err := ShowEntry("Change address", "Enter address:", config.Address)
						if err != nil {
							return err
						}
						return updateConfig(func(config *Config) { config.Address = address })
					})
				case <-mOpenProfilePath.ClickedCh:
					open.Start(getProfilePath())
				case <-mReloadConfig.ClickedCh:
					if err := reload(); err != nil {
						log.Println("Reload config:", err)
					}
				}
			}
		}()
	}

	onExit := func() {}

	systray.Run(onRun, onExit)
}

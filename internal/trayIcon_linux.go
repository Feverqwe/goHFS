//go:build linux

package internal

func TrayIcon(func() (Config, error), func(func(*Config)) error, func() error) {
	loopChan := make(chan string)
	<-loopChan
}

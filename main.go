package main

import (
	"fmt"
	"os"

	"github.com/godbus/dbus/v5"
)
const setBrightness = "org.kde.Solid.PowerManagement.Actions.BrightnessControl.setBrightnessSilent"
const getBrightness = "org.kde.Solid.PowerManagement.Actions.BrightnessControl.brightness"

func exit(code int, msg ...interface{}) {
	if msg != nil {
		fmt.Fprintln(os.Stderr, msg...)
	}
	os.Exit(code)
}

func main() {
	sys, err := dbus.ConnectSystemBus()
	if err != nil {
		exit(1, "Failed to connect to system bus:", err)
	}
	defer sys.Close()

	session, err := dbus.ConnectSessionBus()
	if err != nil {
		exit(1, "Failed to connect to session bus:", err)
	}
	defer session.Close()

	if err = sys.AddMatchSignal(
		dbus.WithMatchSender("org.freedesktop.login1"),
		dbus.WithMatchObjectPath("/org/freedesktop/login1"),
		dbus.WithMatchInterface("org.freedesktop.login1.Manager"),
		dbus.WithMatchMember("PrepareForSleep"),
	); err != nil {
		exit(1, err)
	}

	brightnessControl := session.Object("org.freedesktop.PowerManagement",
		"/org/kde/Solid/PowerManagement/Actions/BrightnessControl")

	c := make(chan *dbus.Signal, 1)
	sys.Signal(c)
	var brightness int
	for sig := range c {
		var gotoSleep bool
		dbus.Store(sig.Body, &gotoSleep)
		if gotoSleep {
			err := brightnessControl.Call(
				getBrightness, 0).Store(&brightness)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		} else {
			// Must set to 100% then to previous to be effective
			err := brightnessControl.Call(
				setBrightness, 0, 10000).Store()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
			err = brightnessControl.Call(
				setBrightness, 0, brightness).Store()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}
}

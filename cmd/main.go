package main

import (
	"github.com/funukonta/autofill-form-v2/robot"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

func main() {

	path, _ := launcher.LookPath()
	u := launcher.New().Bin(path).Headless(true).MustLaunch()
	page := rod.New().ControlURL(u).MustConnect().MustPage("")

	page.MustNavigate("Link to google form")

	robo := robot.NewRobot(page)

	// Pinpoint is the question title
	robo.Write("Kecamatan", "value")

	robo.ScreenShot()

	robo.Submit()

}

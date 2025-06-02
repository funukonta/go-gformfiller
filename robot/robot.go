package robot

import (
	"fmt"
	"os"
	"time"

	"github.com/go-rod/rod"
)

type Robot struct {
	page *rod.Page
}

func NewRobot(robo *rod.Page) *Robot {
	return &Robot{
		page: robo,
	}
}

func (r Robot) Radio(pinpoint string, choise string) {
	find, err := r.page.Timeout(time.Second*5).
		ElementR(".Qr7Oae", pinpoint)
	if err != nil {
		fmt.Println("error looking", err)
		return
	}

	find.MustElementR(`.YEVVod`, choise).MustClick()
}

func (r Robot) Write(pinpoint, answer string) {
	find, err := r.page.Timeout(time.Second*5).
		ElementR(".Qr7Oae", pinpoint)
	if err != nil {
		fmt.Println("error looking", err)
		return
	}

	find.MustWaitStable().
		MustElement(`.zHQkBf`).
		MustInput(answer)
}

func (r Robot) Submit() {
	r.page.MustElement(SUBMIT_BUTTON).MustClick()
}

func (r Robot) Next() {
	r.page.MustElement(NEXT_BUTTON).MustClick()
}

func (r Robot) ScreenShot() {
	name := fmt.Sprintf("../screenshot/%s_%d.png", time.Now().Format("20060102_03"), screenShotDir())
	r.page.MustScreenshot(name)
}

func screenShotDir() int {
	dirPath := "../screenshot/"

	// Ensure the directory exists
	err := os.MkdirAll(dirPath, os.ModePerm)
	if err != nil {
		fmt.Println("Error creating directory:", err)
		return -1
	}

	// Read the directory contents
	dir, err := os.ReadDir(dirPath)
	if err != nil {
		fmt.Println("Error reading directory:", err)
		return -1
	}

	return len(dir) + 1

}

package robot

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/go-rod/rod"
)

type Robot struct {
	page *rod.Page
}

func NewRobot(page *rod.Page) *Robot {
	return &Robot{page: page}
}

func (r *Robot) Radio(pinpoint, choice string) {
	find, err := r.findQuestion(pinpoint)
	if err != nil {
		fmt.Println("error looking", err)
		return
	}

	find.MustElementR(`.YEVVod`, regexp.QuoteMeta(choice)).MustClick()
}

func (r *Robot) Write(pinpoint, answer string) {
	find, err := r.findQuestion(pinpoint)
	if err != nil {
		fmt.Println("error looking", err)
		return
	}

	find.MustWaitStable().MustElement(`.zHQkBf`).MustInput(answer)
}

func (r *Robot) Scale(pinpoint string, value int) {
	find, err := r.findQuestion(pinpoint)
	if err != nil {
		fmt.Println("error looking", err)
		return
	}

	xpath := fmt.Sprintf(`.//*[@role="radio" and @aria-label="%d"]/ancestor::label[1]`, value)
	find.MustElementX(xpath).MustClick()
}

func (r *Robot) CheckEmail() bool {
	r.page.MustWaitStable()
	return r.page.MustEval(`() => {
		const containers = Array.from(document.querySelectorAll('.geS5n, .QztlMc, .Qr7Oae'));
		const emailSection = containers.find(el => /(^|\s)Email(\s|$)/i.test((el.innerText || '').replace(/\s+/g, ' ').trim()));
		if (!emailSection) return false;

		const checkbox = emailSection.querySelector('[role="checkbox"]');
		if (!checkbox) return false;

		if (checkbox.getAttribute('aria-checked') !== 'true') {
			const target = checkbox.closest('label') || checkbox;
			target.click();
		}

		return checkbox.getAttribute('aria-checked') === 'true';
	}`).Bool()
}

func (r *Robot) Submit() {
	r.page.MustElementR(`[role="button"]`, `^(Kirim|Submit)$`).MustClick()
	r.page.MustWaitStable()
}

func (r *Robot) ClearForm() {
	r.page.MustElementR(`[role="button"]`, `^(Berikutnya|Clear form)$`).MustClick()
	time.Sleep(750 * time.Millisecond)
	r.page.MustWaitStable()

	// r.page.MustElementR(`[role="button"]`, `^(Clear form)$`).MustClick()
	r.page.MustElement("body > div.NBxL9e.iWO5td > div > div.I7OXgf.xdwSIe.ZEeHrd.Inn9w.iWO5td > div.OE6hId.J9fJmf > div:nth-child(2)").MustClick()
	time.Sleep(750 * time.Millisecond)
}

func (r *Robot) Next() {
	r.page.MustWaitStable().MustElementR(`[role="button"]`, `^(Berikutnya|Next)$`).MustClick()
	time.Sleep(750 * time.Millisecond)
	r.page.MustWaitStable()
}

func (r *Robot) Screenshot() string {
	path := screenshotPath("form")
	r.page.MustScreenshot(path)
	return path
}

func (r *Robot) ScreenshotFullPage() string {
	path := screenshotPath("form-full")
	r.page.MustScreenshotFullPage(path)
	return path
}

// ScreenShot keeps backward compatibility with the previous method name.
func (r *Robot) ScreenShot() string {
	return r.Screenshot()
}

func (r *Robot) findQuestion(pinpoint string) (*rod.Element, error) {
	return r.page.Timeout(5*time.Second).ElementR(".Qr7Oae", regexp.QuoteMeta(pinpoint))
}

func screenshotPath(prefix string) string {
	dirPath := "screenshots"
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		panic(fmt.Errorf("create screenshot directory: %w", err))
	}

	fileName := fmt.Sprintf("%s_%s.png", prefix, time.Now().Format("20060102_150405"))
	return filepath.Join(dirPath, fileName)
}

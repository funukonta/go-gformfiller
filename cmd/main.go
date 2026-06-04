package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/url"
	"os"

	"github.com/funukonta/autofill-form-v2/robot"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
)

const (
	browserPort       = "9222"
	namesFile         = "data/names.json"
	usedNamesFile     = "used-names.json"
	respondentLogFile = "respondents.json"
	iterationCount    = 160
	formURL           = "https://docs.google.com/forms/d/e/1FAIpQLSdp5Gg5Wynfsm584Y5G-EL-1p3V5kCM_AxvRuiFFssJ_b0-iw/viewform"
)

const strongestCompanyReputationQuestion = "Saya menilai CV Timur Logam memberikan informasi transaksi sesuai dengan kondisi yang sebenarnya."

var companyReputationQuestions = []string{
	"Saya menilai CV Timur Logam memiliki reputasi yang sesuai dengan informasi yang beredar di industri jual beli besi bekas.",
	"Saya menilai CV Timur Logam dikenal konsisten dalam menjalankan bisnis jual beli besi bekas.",
	strongestCompanyReputationQuestion,
	"Saya merasa CV Timur Logam memberikan solusi saat terjadi kendala dalam transaksi.",
}

var serviceQualityQuestions = []string{
	"Saya melihat fasilitas fisik (gudang, alat berat, alat las, kendaraan operasional) CV Timur Logam dalam kondisi layak digunakan.",
	"Saya menerima pelayanan sesuai dengan waktu yang dijanjikan.",
	"Saya mendapatkan respons cepat saat menyampaikan kebutuhan saya sebagai pelanggan.",
	"Saya merasa yakin terhadap profesionalisme karyawan CV Timur Logam.",
	"Saya merasa CV Timur Logam memahami kebutuhan saya sebagai pelanggan selama proses transaksi.",
}

var customerTrustQuestions = []string{
	"Saya percaya CV Timur Logam memiliki niat baik dalam melayani pelanggan.",
	"Saya percaya CV Timur Logam mampu menjalankan transaksi dengan aman.",
	"Saya percaya CV Timur Logam akan menepati kesepakatan dengan saya.",
	"Saya bersedia mengandalkan CV Timur Logam dalam melakukan transaksi jual beli besi bekas.",
}

var purchaseIntentionQuestions = []string{
	"Saya berniat melakukan transaksi dalam waktu dekat.",
	"Saya bersedia merekomendasikan CV Timur Logam kepada orang lain.",
	"Saya menjadikan CV Timur Logam sebagai pilihan utama dibandingkan perusahaan lain.",
	"Saya tertarik untuk mencari informasi lebih lanjut tentang CV Timur Logam.",
}

type respondent struct {
	Name            string `json:"name"`
	Phone           string `json:"phone"`
	Age             string `json:"age"`
	Gender          string `json:"gender"`
	Domicile        string `json:"domicile"`
	Occupation      string `json:"occupation"`
	OtherOccupation string `json:"otherOccupation,omitempty"`
}

type responsePlan struct {
	Respondent respondent     `json:"respondent"`
	Scores     map[string]int `json:"scores"`
}

type iterationRecord struct {
	Iteration int          `json:"iteration"`
	Submitted bool         `json:"submitted"`
	Plan      responsePlan `json:"plan"`
}

type namePool struct {
	Male   []string `json:"male"`
	Female []string `json:"female"`
	Total  int      `json:"total"`
}

func (p *namePool) TotalPool() int {
	return len(p.Male) + len(p.Female)
}

type weightedOption[T any] struct {
	Value  T
	Weight int
}

func main() {
	mustValidateURL(formURL)

	browserControlURL := launcher.MustResolveURL(browserPort)
	browser := rod.New().ControlURL(browserControlURL).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage(formURL).MustWaitLoad().MustWaitStable()
	robo := robot.NewRobot(page)

	masterNames := mustLoadNamePool(namesFile)
	usedNames := mustLoadNamePoolOrEmpty(usedNamesFile)
	availableNames := buildAvailableNamePool(masterNames, usedNames)
	mustHaveEnoughNames(availableNames, iterationCount)

	records := make([]iterationRecord, 0, iterationCount)

	iterationNeed := iterationCount - usedNames.TotalPool()
	if iterationNeed < 0 {
		fmt.Println("already meet iteration count with available names, no need to fill more forms")
		return
	}

	for iteration := 1; iteration <= iterationNeed; iteration++ {
		page.MustNavigate(formURL).MustWaitLoad().MustWaitStable()

		plan := buildResponsePlan(&availableNames, &usedNames)
		fmt.Println("testtt")
		robo.ClearForm()

		emailCheck := robo.CheckEmail()

		if emailCheck {
			fmt.Printf("[%d/%d] checked Email checkbox\n", iteration, iterationCount)
		}

		page.MustWaitStable()
		fillRespondentSection(robo, plan.Respondent)
		robo.Next()

		// this next is needed, don't edit
		robo.Next()

		fillScaleSection(robo, companyReputationQuestions, plan.Scores)
		robo.Next()

		fillScaleSection(robo, serviceQualityQuestions, plan.Scores)
		robo.Next()

		fillScaleSection(robo, customerTrustQuestions, plan.Scores)
		robo.Next()

		fillScaleSection(robo, purchaseIntentionQuestions, plan.Scores)
		robo.Next()

		// Submit the form
		robo.Submit()

		records = append(records, iterationRecord{
			Iteration: iteration,
			Submitted: true,
			Plan:      plan,
		})

		mustWriteNamePool(usedNamesFile, usedNames)
		mustWriteRespondentLog(respondentLogFile, records)

		fmt.Printf("[%d/%d] filled form for %s\n", iteration, iterationNeed, plan.Respondent.Name)
	}

	fmt.Println("finished all iterations without submitting")
	fmt.Println("used names saved to", usedNamesFile)
	fmt.Println("respondent log saved to", respondentLogFile)
}

func fillRespondentSection(robo *robot.Robot, data respondent) {
	robo.Write("Nama", data.Name)
	robo.Write("Nomor HP", data.Phone)
	robo.Radio("Umur", data.Age)
	robo.Radio("Jenis Kelamin", data.Gender)
	robo.Write("Domisili", data.Domicile)

	if data.Occupation == "Yang lain:" {
		robo.Radio("Pekerjaan", data.Occupation)
		robo.Write("Pekerjaan", data.OtherOccupation)
	} else {
		robo.Radio("Pekerjaan", data.Occupation)
	}
}

func fillScaleSection(robo *robot.Robot, questions []string, scores map[string]int) {
	for _, question := range questions {
		robo.Scale(question, scores[question])
	}
}

func buildResponsePlan(availableNames, usedNames *namePool) responsePlan {
	gender := pickGender(availableNames)
	name := takeUniqueName(gender, availableNames, usedNames)

	respondentData := respondent{
		Gender:   gender,
		Name:     name,
		Phone:    randomPhone(),
		Age:      randomAge(),
		Domicile: randomDomicile(),
	}

	occupation, otherOccupation := randomOccupation()
	respondentData.Occupation = occupation
	respondentData.OtherOccupation = otherOccupation

	return responsePlan{
		Respondent: respondentData,
		Scores:     buildPositiveScores(),
	}
}

func buildPositiveScores() map[string]int {
	scores := map[string]int{}

	for _, question := range allScaleQuestions() {
		scores[question] = positiveScore()
	}

	scores[strongestCompanyReputationQuestion] = 5
	return scores
}

func allScaleQuestions() []string {
	questions := make([]string, 0, len(companyReputationQuestions)+len(serviceQualityQuestions)+len(customerTrustQuestions)+len(purchaseIntentionQuestions))
	questions = append(questions, companyReputationQuestions...)
	questions = append(questions, serviceQualityQuestions...)
	questions = append(questions, customerTrustQuestions...)
	questions = append(questions, purchaseIntentionQuestions...)
	return questions
}

func pickGender(availableNames *namePool) string {
	hasMale := len(availableNames.Male) > 0
	hasFemale := len(availableNames.Female) > 0

	switch {
	case hasMale && hasFemale:
		return pickWeighted([]weightedOption[string]{
			{Value: "Pria", Weight: 75},
			{Value: "Wanita", Weight: 25},
		})
	case hasMale:
		return "Pria"
	case hasFemale:
		return "Wanita"
	default:
		panic("no available names left")
	}
}

func takeUniqueName(gender string, availableNames, usedNames *namePool) string {
	if gender == "Wanita" {
		name, remaining := takeRandomName(availableNames.Female)
		availableNames.Female = remaining
		usedNames.Female = append(usedNames.Female, name)
		return name
	}

	name, remaining := takeRandomName(availableNames.Male)
	availableNames.Male = remaining
	usedNames.Male = append(usedNames.Male, name)
	return name
}

func takeRandomName(names []string) (string, []string) {
	if len(names) == 0 {
		panic("no names available")
	}

	index := rand.IntN(len(names))
	name := names[index]
	remaining := append(names[:index:index], names[index+1:]...)
	return name, remaining
}

func randomPhone() string {
	return fmt.Sprintf("08%010d", rand.IntN(10000000000))
}

func randomAge() string {
	return pickWeighted([]weightedOption[string]{
		{Value: "36 - 45 Tahun", Weight: 40},
		{Value: "Diatas 45 Tahun", Weight: 30},
		{Value: "26 - 35 Tahun", Weight: 25},
		{Value: "17 - 25 Tahun", Weight: 5},
	})
}

func randomDomicile() string {
	category := pickWeighted([]weightedOption[string]{
		{Value: "surabaya", Weight: 75},
		{Value: "east-java", Weight: 15},
		{Value: "java-outside-east-java", Weight: 10},
	})

	switch category {
	case "east-java":
		cities := []string{"Gresik", "Lamongan", "Sidoarjo", "Mojokerto", "Malang"}
		return cities[rand.IntN(len(cities))]
	case "java-outside-east-java":
		cities := []string{"Jakarta", "Bekasi", "Tangerang", "Bandung", "Semarang"}
		return cities[rand.IntN(len(cities))]
	default:
		return "Surabaya"
	}
}

func randomOccupation() (string, string) {
	occupation := pickWeighted([]weightedOption[string]{
		{Value: "Wiraswasta", Weight: 65},
		{Value: "Karyawan Swasta", Weight: 20},
		{Value: "PNS/BUMN", Weight: 10},
		{Value: "Yang lain:", Weight: 5},
	})

	if occupation != "Yang lain:" {
		return occupation, ""
	}

	otherOptions := []string{"Kontraktor", "Supplier Besi", "Pedagang Material"}
	return occupation, otherOptions[rand.IntN(len(otherOptions))]
}

func positiveScore() int {
	return pickWeighted([]weightedOption[int]{
		{Value: 3, Weight: 10},
		{Value: 4, Weight: 30},
		{Value: 5, Weight: 60},
	})
}

func pickWeighted[T any](options []weightedOption[T]) T {
	totalWeight := 0
	for _, option := range options {
		totalWeight += option.Weight
	}

	pick := rand.IntN(totalWeight)
	current := 0
	for _, option := range options {
		current += option.Weight
		if pick < current {
			return option.Value
		}
	}

	return options[len(options)-1].Value
}

func mustLoadNamePool(path string) namePool {
	content, err := os.ReadFile(path)
	if err != nil {
		panic(fmt.Errorf("read name pool %q: %w", path, err))
	}

	var names namePool
	if err := json.Unmarshal(content, &names); err != nil {
		panic(fmt.Errorf("parse name pool %q: %w", path, err))
	}

	if len(names.Male) != 170 || len(names.Female) != 170 {
		panic(fmt.Errorf("invalid name pool: expected 170 male and 170 female names, got %d male and %d female", len(names.Male), len(names.Female)))
	}

	return names
}

func mustLoadNamePoolOrEmpty(path string) namePool {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return namePool{}
		}
		panic(fmt.Errorf("read used names %q: %w", path, err))
	}

	var names namePool
	if err := json.Unmarshal(content, &names); err != nil {
		panic(fmt.Errorf("parse used names %q: %w", path, err))
	}

	return names
}

func buildAvailableNamePool(masterNames, usedNames namePool) namePool {
	usedMale := make(map[string]struct{}, len(usedNames.Male))
	for _, name := range usedNames.Male {
		usedMale[name] = struct{}{}
	}

	usedFemale := make(map[string]struct{}, len(usedNames.Female))
	for _, name := range usedNames.Female {
		usedFemale[name] = struct{}{}
	}

	available := namePool{}
	for _, name := range masterNames.Male {
		if _, exists := usedMale[name]; !exists {
			available.Male = append(available.Male, name)
		}
	}

	for _, name := range masterNames.Female {
		if _, exists := usedFemale[name]; !exists {
			available.Female = append(available.Female, name)
		}
	}

	return available
}

func mustHaveEnoughNames(availableNames namePool, needed int) {
	totalAvailable := len(availableNames.Male) + len(availableNames.Female)
	if totalAvailable < needed {
		panic(fmt.Errorf("not enough unique names left: need %d, available %d", needed, totalAvailable))
	}
}

func mustWriteNamePool(path string, names namePool) {
	content, err := json.MarshalIndent(names, "", "  ")
	if err != nil {
		panic(fmt.Errorf("marshal name pool %q: %w", path, err))
	}

	if err := os.WriteFile(path, content, 0o644); err != nil {
		panic(fmt.Errorf("write name pool %q: %w", path, err))
	}
}

func mustWriteRespondentLog(path string, records []iterationRecord) {
	content, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		panic(fmt.Errorf("marshal respondent log: %w", err))
	}

	if err := os.WriteFile(path, content, 0o644); err != nil {
		panic(fmt.Errorf("write respondent log %q: %w", path, err))
	}
}

func mustValidateURL(rawURL string) {
	parsedURL, err := url.ParseRequestURI(rawURL)
	if err != nil || parsedURL.Scheme == "" || parsedURL.Host == "" {
		panic(fmt.Errorf("invalid url %q: %w", rawURL, err))
	}
}

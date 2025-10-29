package main

import (
	"fmt"
	"os"
	"os/user"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-sam/colours"
	"github.com/go-sam/utils"
	tw "github.com/go-sam/typewriter"
	"github.com/kpechenenko/rword"
)

/// --------------------------------------------------------------- ///

var typer tw.Typewriter = tw.Typewriter{}
var wordGen *rword.Generator

type HeaderOptions struct {
	TextColour  colours.Colour
	ArrowColour colours.Colour
	NoLineBreak bool
}

/// --------------------------------------------------------------- ///

func main() {
	initWordGenerator()

	introSection()

	newFormulaeSection()

	var outdatedFormulae = generateOutdatedFormulaeNames()
	var formula2version = make(map[string][]string)
	var formula2colour = make(map[string]colours.Colour)
	setFormulaeProperties(outdatedFormulae, &formula2version, &formula2colour)

	outdatedFormulaeSection(outdatedFormulae)

	listOutdatedFormulaeSection(outdatedFormulae, formula2version)

	upgradeFormulaeSection(outdatedFormulae, formula2colour, formula2version)
}

/// --------------------------------------------------------------- ///

func createHeader(text string, opts HeaderOptions) string {
	var builder strings.Builder

	textColour := opts.TextColour
	if textColour == "" {
		textColour = colours.Orange
	}

	arrowColour := opts.ArrowColour
	if arrowColour == "" {
		arrowColour = colours.DarkBlue
	}

	builder.WriteString(arrowColour.Apply("==> "))
	builder.WriteString(textColour.Apply(text))

	if !opts.NoLineBreak {
		builder.WriteString("\n")
	}

	return builder.String()
}

func typeText(text string, typingSpeed int) {
	typer.SetText(text)
	typer.SetSpeed(typingSpeed)
	typer.Type()
}

func randomWait() {
	time.Sleep(time.Duration(utils.RandIntRange(5, 10)) * time.Second)
}

func initWordGenerator() {
	var err error
	wordGen, err = rword.New()
	if err != nil {
		panic(err)
	}
}

func getWord() string {
	return wordGen.Word()
}

func getWordCapitalised() string {
	return utils.Capitalise(getWord())
}

func getWordWithLength(length int) string {
	i := utils.RandInt(10)

	if i >= 8 {
		return getWordLibWithLength(length)
	}

	return wordGen.Str(length)
}

func getWordLib() string {
	return "lib" + wordGen.Word()
}

func getWordLibWithLength(length int) string {
	return "lib" + wordGen.Str(length)
}

/// --------------------------------------------------------------- ///

// ==> Updating Homebrew...
func introSection() {
	introText := createHeader("Updating Homebrew...", HeaderOptions{})
	typeText(introText, 125)
	randomWait()

	i := utils.RandInt(10)

	if i >= 9 {
		typeText("Already up-to-date.\n", 100)
		os.Exit(0)
	}

	typeText(updateTaps(), 60)
	randomWait()
}

// ==> New Formulae
func newFormulaeSection() {
	newFormulaeText := createHeader("New Formulae", HeaderOptions{})
	typeText(newFormulaeText, 100)
	randomWait()
	typeText(getFormulaeItems(), 80)
	randomWait()
}

// ==> Outdated Formulae
func outdatedFormulaeSection(formulae []string) {
	outdatedFormulaeText := createHeader("Outdated Formulae", HeaderOptions{})
	typeText(outdatedFormulaeText, 100)
	randomWait()

	text, formulae := getOutdatedFormulaeText(formulae)
	typeText(text, 80)
	randomWait()
}

// ==> Upgrading X outdated packages:
func listOutdatedFormulaeSection(formulae []string, formula2version map[string][]string) {
	headerText := fmt.Sprintf("Upgrading %d outdated packages:\n", len(formulae))
	header := createHeader(headerText, HeaderOptions{
		ArrowColour: colours.Green,
	})
	typeText(header, 100)
	randomWait()

	// text := upgradeOutdatedFormulae(formulae, formula2version, formula2colour)
	var upgradingXOutdatedPackages = listOutdatedFormulaeToUpgrade(formulae, &formula2version)
	text := upgradingXOutdatedPackages

	typeText(text, 70)
	randomWait()
}

func upgradeFormulaeSection(formulae []string, formula2colour map[string]colours.Colour, formula2version map[string][]string) {
	header := fetchingDownloadsHeader(formulae, formula2colour)
	typeText(header, 100)
	randomWait()

	for _, f := range formulae {
		versions := formula2version[f]
		colour := formula2colour[f]
		var text string

		// ==> Fetching X
		typeText(fetchingPackageText(f, colour), 100)
		randomWait()

		// ==> Downloading [URL]
		typeText(packageDownloadText(f, versions[1]), utils.RandIntRange(100, 500))
		randomWait()

		// ==> Upgrading X
		header := upgradingFormulaHeader(f, versions[0], versions[1], colour)
		typeText(header, 200)
		randomWait()

		// ==> Pouring X OR ==> Patching X
		var patching = false
		if utils.RandInt(6) >= 3 {
			text = patchFormula(f, versions[1])
			patching = true
		} else {
			text = pourFormula(f, versions[1])
		}
		typeText(text, utils.RandIntRange(60, 200))
		randomWait()
		randomWait()
		randomWait()
		randomWait()

		// 🍺 complete
		typeText(installComplete(f, versions[1], patching), 70)

		// Running `brew cleanup`
		typeText(cleanupFormula(f, versions[1]), 70)
		randomWait()
	}

	randomWait()
}

/// --------------------------------------------------------------- ///

func updateTaps() string {
	var builder strings.Builder
	i := utils.RandInt(12)

	builder.WriteString(fmt.Sprintf("Updated %d taps\n", i))

	if i == 0 {
		return builder.String()
	}

	builder.WriteString("(")
	for v := range i {
		if v == i-1 {
			builder.WriteString("and " + getRandomTap())
		} else {
			builder.WriteString(getRandomTap() + ", ")
		}
	}
	builder.WriteString(").\n")

	return builder.String()
}

func getRandomTap() string {
	return "homebrew/" + getWord()
}

func getFormulaeItems() string {
	var builder strings.Builder
	i := utils.RandInt(20) + 4

	for range i {
		x := fmt.Sprintf(
			"%s: %s\n",
			colours.ApplyRandomRGBColour(getWord()),
			genRandomSentence())

		builder.WriteString(x)
	}

	return builder.String()
}

func genRandomSentence() string {
	var builder strings.Builder
	i := utils.RandInt(6) + 4

	builder.WriteString(getWordCapitalised() + " ")

	for range i - 1 {
		builder.WriteString(getWord() + " ")
	}

	return builder.String()
}

func generateOutdatedFormulaeNames() []string {
	i := utils.RandInt(32) + 4

	formulae := make([]string, 0)

	for range i {
		length := utils.RandInt(4) + 4
		w := getWordWithLength(length)
		formulae = append(formulae, w)
	}
	sort.Strings(formulae)

	return formulae
}

func formatOutdatedFormulae(words []string) string {
	var builder strings.Builder

	for i := 0; i < len(words); i += 2 {
		word1 := words[i]
		var word2 string

		if i+1 < len(words) {
			word2 = words[i+1]
		}

		if len(word1) <= 7 {
			word1 += "\t"
		}

		builder.WriteString(
			fmt.Sprintf("%s\t\t%s\n",
				colours.ApplyRandomRGBColour(word1),
				colours.ApplyRandomRGBColour(word2)))
	}

	builder.WriteString("\n")
	return builder.String()
}

func getOutdatedFormulaeInfoText(items int) string {
	var builder strings.Builder

	var number = colours.Orange.Apply(strconv.Itoa(items))
	builder.WriteString(fmt.Sprintf("You have %s outdated formulae installed.\n", number))

	builder.WriteString(fmt.Sprintf("You can upgrade them with %s\n", colours.Orange.Apply("brew upgrade")))
	builder.WriteString(fmt.Sprintf("or list them with %s.\n", colours.Orange.Apply("brew outdated")))

	return builder.String()
}

func getOutdatedFormulaeText(formulae []string) (string, []string) {
	var builder strings.Builder

	formattedFormulae := formatOutdatedFormulae(formulae)
	infoText := getOutdatedFormulaeInfoText(len(formulae))

	builder.WriteString(formattedFormulae)
	builder.WriteString(infoText)

	return builder.String(), formulae
}

func genRandomVersion() (string, string) {
	var major = utils.RandInt(100)
	var minor = utils.RandInt(99)
	var newMajor = utils.RandIntRange(major, major+3)
	var newMinor = utils.RandIntRange(minor+1, minor+10)

	currentVersion := fmt.Sprintf("%d.%d", major, minor)
	newVersion := fmt.Sprintf("%d.%d", newMajor, newMinor)

	return currentVersion, newVersion
}

func setFormulaeProperties(
	formulae []string,
	formula2version *map[string][]string,
	formula2colour *map[string]colours.Colour) {

	for _, f := range formulae {
		versionCurrent, versionNew := genRandomVersion()
		colour := colours.RandomRGBColour()

		(*formula2version)[f] = make([]string, 2)
		(*formula2version)[f][0] = versionCurrent
		(*formula2version)[f][1] = versionNew
		(*formula2colour)[f] = colour
	}
}

// ==> Upgrading X outdated package
func listOutdatedFormulaeToUpgrade(formulae []string, formula2version *map[string][]string) string {
	var builder strings.Builder

	for _, f := range formulae {
		versionCurrent, versionNew := (*formula2version)[f][0], (*formula2version)[f][1]

		builder.WriteString(fmt.Sprintf("%s %s -> %s\n", f, versionCurrent, versionNew))
	}

	return builder.String()
}

// ==> Fetching downloads for: X
func fetchingDownloadsHeader(formulae []string, formula2colour map[string]colours.Colour) string {
	var builder strings.Builder

	builder.WriteString(createHeader("Fetching downloads for: ", HeaderOptions{
		ArrowColour: colours.Green,
		NoLineBreak: true,
	}))

	for i, f := range formulae {
		colour := formula2colour[f]

		if i == len(formulae)-1 {
			builder.WriteString(colours.Orange.Apply("and ") + colour.Apply(f))
		} else {
			builder.WriteString(colour.Apply(f) + colours.Orange.Apply(", "))
		}
	}
	builder.WriteString("\n")

	return builder.String()
}

// ==> Fetching X
func fetchingPackageText(formula string, colour colours.Colour) string {
	var builder strings.Builder

	builder.WriteString(createHeader("Fetching ", HeaderOptions{
		ArrowColour: colours.Green,
		NoLineBreak: true,
	}))
	builder.WriteString(colour.Apply(formula) + "\n")

	r := utils.RandInt(6)
	if r <= 1 {
		builder.WriteString(getBuildWarning(formula))
	}

	return builder.String()
}

// ==> Fetching downloads for: X
func fetchingDownloadsText(formulae []string, formula2version *map[string][]string, formula2colour *map[string]colours.Colour) string {
	var builder strings.Builder

	for _, f := range formulae {
		version := (*formula2version)[f][1]
		colour := (*formula2colour)[f]

		text := fetchingPackageText(f, colour)
		builder.WriteString(text)

		// ==> Downloading [URL]
		text = packageDownloadText(f, version)
		builder.WriteString(text)
	}

	return builder.String()
}

func genRandomDownloadURL(formula string, version string) string {
	var r = utils.RandInt(6)
	var url string

	if r <= 2 {
		sha256 := fmt.Sprintf("sha256:%d%s%d", utils.RandInt(100), getWord(), utils.RandInt(100))
		url = fmt.Sprintf("https://ghcr.io/v2/homebrew/core/%s/blobs/%s", formula, sha256)
	} else if r <= 4 {
		url = fmt.Sprintf("https://download.gnome.org/sources/%s/%s/%s-%s.tar.xz", formula, version, formula, version)
	} else {
		url = fmt.Sprintf("https://nlnetlabs.nl/downloads/%s/%s-%s.tar.gz", formula, formula, version)
	}

	return url
}

func getBuildWarning(formula string) string {
	var builder strings.Builder
	var s string

	var warning = colours.Yellow.Bold().Apply("Warning:")
	s = fmt.Sprintf("%s Building %s from source as the bottle needs:\n", warning, formula)
	builder.WriteString(s)

	builder.WriteString("- `HOMEBREW_CELLAR=/opt/homebrew/Cellar`\n")
	builder.WriteString("- `HOMEBREW_PREFIX=/opt/homebrew`\n")

	return builder.String()
}

func packageDownloadText(formula string, version string) string {
	var builder strings.Builder

	url := genRandomDownloadURL(formula, version)

	builder.WriteString(createHeader("Downloading "+url, HeaderOptions{
		ArrowColour: colours.Green,
	}))
	builder.WriteString("######################################################################### 100.0%\n")

	return builder.String()
}

// ==> Upgrading X
func upgradingFormulaHeader(formula, oldVersion, newVersion string, colour colours.Colour) string {
	var builder strings.Builder

	builder.WriteString(createHeader("Upgrading ", HeaderOptions{
		ArrowColour: colours.Green,
		NoLineBreak: true,
	}))
	builder.WriteString(colour.Apply(formula) + "\n")
	builder.WriteString(oldVersion + " -> " + newVersion + "\n")

	return builder.String()
}

// 🍺  Install complete
func installComplete(formula, version string, makeInstall bool) string {
	username := getUsername()
	filesAndSize := randomFilesAndSize()
	var text string

	if makeInstall {
		text = fmt.Sprintf(
			"🍺  /Users/%s/homebrew/Cellar/%s@%s/%s.%d: %s, built in %d minutes %d seconds\n",
			username,
			formula,
			version,
			version,
			utils.RandIntRange(1, 20),
			filesAndSize,
			utils.RandIntRange(1, 10),
			utils.RandIntRange(1, 60))
	} else {
		text = fmt.Sprintf("🍺  /Users/%s/homebrew/Cellar/%s/%s: %s\n", username, formula, version, filesAndSize)
	}

	return text
}

// ==> Pouring X
func pourFormula(formula, version string) string {
	var builder strings.Builder

	headerText := fmt.Sprintf("Pouring %s--%s.arm64_tahoe.bottle.tar.gz", formula, version)
	builder.WriteString(createHeader(headerText, HeaderOptions{}))

	return builder.String()
}

func getUsername() string {
	currentUser, err := user.Current()
	if err != nil {
		return "root"
	}

	return currentUser.Username
}

func randomFilesAndSize() string {
	files1 := utils.RandInt(10)
	files2 := utils.RandInt(1000)
	size := utils.RandFloat(0.0, 10.0)

	return fmt.Sprintf("%d,%d files, %.2fGB", files1, files2, size)
}

// ==> Patching X
func patchFormula(formula, version string) string {
	var builder strings.Builder

	username := getUsername()

	builder.WriteString(createHeader("Patching", HeaderOptions{}))
	builder.WriteString(createHeader("Applying "+version+"-sysconfig.diff", HeaderOptions{}))
	builder.WriteString(createHeader("./configure --enable-ipv6 --datarootdir=/Users/"+username+"/homebrew/", HeaderOptions{}))
	builder.WriteString(createHeader("make install", HeaderOptions{}))

	return builder.String()
}

func cleanupHint() string {
	text := "Disable this behaviour by setting `HOMEBREW_NO_INSTALL_CLEANUP=1`.\n" +
		"Hide these hints with `HOMEBREW_NO_ENV_HINTS=1` (see `man brew`).\n"

	return text
}

// Running `brew cleanup`
func cleanupFormula(formula, version string) string {
	var builder strings.Builder

	header := createHeader(fmt.Sprintf("Running `brew cleanup %s`...", formula), HeaderOptions{})
	builder.WriteString(header)

	if utils.RandInt(6) >= 4 {
		builder.WriteString(cleanupHint())
	}

	text := fmt.Sprintf("Removing: /Users/sebastiao.casaleiro/homebrew/Cellar/%s/%s... (%s)\n", formula, version, randomFilesAndSize())
	builder.WriteString(text)

	if utils.RandInt(6) >= 4 {
		kb := utils.RandFloat(10.0, 100.0)
		text = fmt.Sprintf("Removing: /Users/sebastiao.casaleiro/Library/Caches/Homebrew/%s_bottle_manifest--%s... (%.1fKB)\n", formula, version, kb)
		builder.WriteString(text)
	}

	if utils.RandInt(6) >= 4 {
		mb := utils.RandFloat(0.0, 500.0)
		text = fmt.Sprintf("Removing: /Users/sebastiao.casaleiro/Library/Caches/Homebrew/%s--%s... (%.1fMB)\n", formula, version, mb)
		builder.WriteString(text)
	}

	return builder.String()
}

/// --------------------------------------------------------------- ///

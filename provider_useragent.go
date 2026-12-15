package faker

import (
	"fmt"
	"time"
)

// Provenance: user agent tokens translated from fakerphp/faker v1.24.1
// (src/Faker/Provider/UserAgent.php), MIT License.
var (
	uaUserAgents = []string{"firefox", "chrome", "internetExplorer", "opera", "safari", "msedge"}

	uaWindowsPlatformTokens = []string{
		"Windows NT 6.2", "Windows NT 6.1", "Windows NT 6.0", "Windows NT 5.2", "Windows NT 5.1",
		"Windows NT 5.01", "Windows NT 5.0", "Windows NT 4.0", "Windows 98; Win 9x 4.90", "Windows 98",
		"Windows 95", "Windows CE",
	}

	uaLinuxProcessors = []string{"i686", "x86_64"}
	uaMacProcessors   = []string{"Intel", "PPC", "U; Intel", "U; PPC"}
	uaLanguages       = []string{"en-US", "sl-SI", "nl-NL"}
)

// MacProcessor returns a random macOS processor token.
//
// PHP equivalent: Faker\Provider\UserAgent::macProcessor.
func (g *Generator) MacProcessor() string {
	return g.pickString(uaMacProcessors)
}

// LinuxProcessor returns a random Linux processor token.
//
// PHP equivalent: Faker\Provider\UserAgent::linuxProcessor.
func (g *Generator) LinuxProcessor() string {
	return g.pickString(uaLinuxProcessors)
}

// UserAgent returns a random browser User-Agent string.
//
// PHP equivalent: Faker\Provider\UserAgent::userAgent.
func (g *Generator) UserAgent() string {
	switch g.pickString(uaUserAgents) {
	case "firefox":
		return g.Firefox()
	case "chrome":
		return g.Chrome()
	case "internetExplorer":
		return g.InternetExplorer()
	case "opera":
		return g.Opera()
	case "safari":
		return g.Safari()
	default:
		return g.MSEdge()
	}
}

// Chrome returns a random Chrome User-Agent string.
//
// PHP equivalent: Faker\Provider\UserAgent::chrome.
func (g *Generator) Chrome() string {
	saf := fmt.Sprintf("%d%d", g.rng.IntRange(531, 536), g.rng.IntRange(0, 2))
	p0 := fmt.Sprintf("(%s) AppleWebKit/%s (KHTML, like Gecko) Chrome/%d.0.%d.0 Mobile Safari/%s",
		g.LinuxPlatformToken(), saf, g.rng.IntRange(36, 40), g.rng.IntRange(800, 899), saf)
	p1 := fmt.Sprintf("(%s) AppleWebKit/%s (KHTML, like Gecko) Chrome/%d.0.%d.0 Mobile Safari/%s",
		g.WindowsPlatformToken(), saf, g.rng.IntRange(36, 40), g.rng.IntRange(800, 899), saf)
	p2 := fmt.Sprintf("(%s) AppleWebKit/%s (KHTML, like Gecko) Chrome/%d.0.%d.0 Mobile Safari/%s",
		g.MacPlatformToken(), saf, g.rng.IntRange(36, 40), g.rng.IntRange(800, 899), saf)
	return "Mozilla/5.0 " + g.pickString([]string{p0, p1, p2})
}

// MSEdge returns a random Microsoft Edge User-Agent string.
//
// PHP equivalent: Faker\Provider\UserAgent::msedge.
func (g *Generator) MSEdge() string {
	saf := fmt.Sprintf("%d.%d", g.rng.IntRange(531, 537), g.rng.IntRange(0, 2))
	chrv := fmt.Sprintf("%d.0", g.rng.IntRange(79, 99))
	p0 := fmt.Sprintf("(%s) AppleWebKit/%s (KHTML, like Gecko) Chrome/%s.%d.%d Safari/%s Edg/%s%d.%d",
		g.WindowsPlatformToken(), saf, chrv, g.rng.IntRange(4000, 4844), g.rng.IntRange(10, 99), saf, chrv, g.rng.IntRange(1000, 1146), g.rng.IntRange(0, 99))
	p1 := fmt.Sprintf("(%s) AppleWebKit/%s (KHTML, like Gecko) Chrome/%s.%d.%d Safari/%s Edg/%s%d.%d",
		g.MacPlatformToken(), saf, chrv, g.rng.IntRange(4000, 4844), g.rng.IntRange(10, 99), saf, chrv, g.rng.IntRange(1000, 1146), g.rng.IntRange(0, 99))
	p2 := fmt.Sprintf("(%s) AppleWebKit/%s (KHTML, like Gecko) Chrome/%s.%d.%d Safari/%s EdgA/%s%d.%d",
		g.LinuxPlatformToken(), saf, chrv, g.rng.IntRange(4000, 4844), g.rng.IntRange(10, 99), saf, chrv, g.rng.IntRange(1000, 1146), g.rng.IntRange(0, 99))
	p3 := fmt.Sprintf("(%s) AppleWebKit/%s (KHTML, like Gecko) Version/15.0 EdgiOS/%s%d.%d Mobile/15E148 Safari/%s",
		g.IOSMobileToken(), saf, chrv, g.rng.IntRange(1000, 1146), g.rng.IntRange(0, 99), saf)
	return "Mozilla/5.0 " + g.pickString([]string{p0, p1, p2, p3})
}

// Firefox returns a random Firefox User-Agent string.
//
// PHP equivalent: Faker\Provider\UserAgent::firefox.
func (g *Generator) Firefox() string {
	start := time.Date(2010, 1, 1, 0, 0, 0, 0, g.defaultTZ).Unix()
	end := g.now().Unix()
	ts := g.rng.IntRange(start, end)
	dateStr := time.Unix(ts, 0).In(g.defaultTZ).Format("20060102")
	ver := fmt.Sprintf("Gecko/%s Firefox/%d.0", dateStr, g.rng.IntRange(35, 37))

	p0 := fmt.Sprintf("(%s; %s; rv:1.9.%d.20) %s", g.WindowsPlatformToken(), g.pickString(uaLanguages), g.rng.IntRange(0, 2), ver)
	p1 := fmt.Sprintf("(%s; rv:%d.0) %s", g.LinuxPlatformToken(), g.rng.IntRange(5, 7), ver)
	p2 := fmt.Sprintf("(%s rv:%d.0) %s", g.MacPlatformToken(), g.rng.IntRange(2, 6), ver)
	return "Mozilla/5.0 " + g.pickString([]string{p0, p1, p2})
}

// Safari returns a random Safari User-Agent string.
//
// PHP equivalent: Faker\Provider\UserAgent::safari.
func (g *Generator) Safari() string {
	saf := fmt.Sprintf("%d.%d.%d", g.rng.IntRange(531, 535), g.rng.IntRange(1, 50), g.rng.IntRange(1, 7))
	var ver string
	if g.Boolean() {
		ver = fmt.Sprintf("%d.%d", g.rng.IntRange(4, 5), g.rng.IntRange(0, 1))
	} else {
		ver = fmt.Sprintf("%d.0.%d", g.rng.IntRange(4, 5), g.rng.IntRange(1, 5))
	}
	mobileDevices := []string{"iPhone; CPU iPhone OS", "iPad; CPU OS"}

	p0 := fmt.Sprintf("(Windows; U; %s) AppleWebKit/%s (KHTML, like Gecko) Version/%s Safari/%s",
		g.WindowsPlatformToken(), saf, ver, saf)
	p1 := fmt.Sprintf("(%s rv:%d.0; %s) AppleWebKit/%s (KHTML, like Gecko) Version/%s Safari/%s",
		g.MacPlatformToken(), g.rng.IntRange(2, 6), g.pickString(uaLanguages), saf, ver, saf)
	p2 := fmt.Sprintf("(%s %d_%d_%d like Mac OS X; %s) AppleWebKit/%s (KHTML, like Gecko) Version/%d.0.5 Mobile/8B%d Safari/6%s",
		g.pickString(mobileDevices), g.rng.IntRange(7, 8), g.rng.IntRange(0, 2), g.rng.IntRange(1, 2),
		g.pickString(uaLanguages), saf, g.rng.IntRange(3, 4), g.rng.IntRange(111, 119), saf)
	return "Mozilla/5.0 " + g.pickString([]string{p0, p1, p2})
}

// Opera returns a random Opera User-Agent string.
//
// PHP equivalent: Faker\Provider\UserAgent::opera.
func (g *Generator) Opera() string {
	p0 := fmt.Sprintf("(%s; %s) Presto/2.%d.%d Version/%d.00",
		g.LinuxPlatformToken(), g.pickString(uaLanguages), g.rng.IntRange(8, 12), g.rng.IntRange(160, 355), g.rng.IntRange(10, 12))
	p1 := fmt.Sprintf("(%s; %s) Presto/2.%d.%d Version/%d.00",
		g.WindowsPlatformToken(), g.pickString(uaLanguages), g.rng.IntRange(8, 12), g.rng.IntRange(160, 355), g.rng.IntRange(10, 12))
	return fmt.Sprintf("Opera/%d.%d %s", g.rng.IntRange(8, 9), g.rng.IntRange(10, 99), g.pickString([]string{p0, p1}))
}

// InternetExplorer returns a random Internet Explorer User-Agent string.
//
// PHP equivalent: Faker\Provider\UserAgent::internetExplorer.
func (g *Generator) InternetExplorer() string {
	return fmt.Sprintf("Mozilla/5.0 (compatible; MSIE %d.0; %s; Trident/%d.%d)",
		g.rng.IntRange(5, 11), g.WindowsPlatformToken(), g.rng.IntRange(3, 5), g.rng.IntRange(0, 1))
}

// WindowsPlatformToken returns a random Windows platform token.
//
// PHP equivalent: Faker\Provider\UserAgent::windowsPlatformToken.
func (g *Generator) WindowsPlatformToken() string {
	return g.pickString(uaWindowsPlatformTokens)
}

// MacPlatformToken returns a random macOS platform token.
//
// PHP equivalent: Faker\Provider\UserAgent::macPlatformToken.
func (g *Generator) MacPlatformToken() string {
	return fmt.Sprintf("Macintosh; %s Mac OS X 10_%d_%d",
		g.pickString(uaMacProcessors), g.rng.IntRange(5, 8), g.rng.IntRange(0, 9))
}

// IOSMobileToken returns a random iOS mobile platform token.
//
// PHP equivalent: Faker\Provider\UserAgent::iosMobileToken.
func (g *Generator) IOSMobileToken() string {
	return fmt.Sprintf("iPhone; CPU iPhone OS %d_%d like Mac OS X",
		g.rng.IntRange(13, 15), g.rng.IntRange(0, 2))
}

// LinuxPlatformToken returns a random Linux platform token.
//
// PHP equivalent: Faker\Provider\UserAgent::linuxPlatformToken.
func (g *Generator) LinuxPlatformToken() string {
	return "X11; Linux " + g.pickString(uaLinuxProcessors)
}

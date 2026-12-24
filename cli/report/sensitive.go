package report

import (
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// secretWord is a word that says the value beside it is a secret, in the languages the reports are written in.
const secretWord = `(?:passw(?:or)?d|passwd|pwd|passphrase|wachtwoord|geheim|secret|api[_\-]?key|access[_\-]?key|private[_\-]?key|` +
	`app[_\-]?key|encryption[_\-]?key|credentials?|authorization|bearer|token|dsn|salt|signature|webhook|(?:\b|_)pass\b|user[_\-]?name)`

const openingQuote = "[fFrRbBuU@$]{0,2}([\"'`])"

var (
	keyedValue = regexp.MustCompile("(?i)" + secretWord + "(?:[\\w.\\-]*\\w)?(?:[\"'`]?\\]?\\)?\\s*(?:=>|:=|===?|!==?|=|:)|\\s*:\\s*[\\w<>|?\\[\\]. ]+?\\s*=)\\s*" + openingQuote)

	calledValue = regexp.MustCompile(`(?i)` + secretWord + `\w*\(\s*` + openingQuote)

	defaultValue = regexp.MustCompile("(?i)(?:env|getenv|environ\\.get|config|define|putenv|setting|GetEnvironmentVariable)\\(\\s*[\"'][^\"']*" + secretWord + "[^\"']*[\"']\\s*,\\s*" + openingQuote)

	signInCall = regexp.MustCompile(`(?i)\b(?:with(?:Basic|Digest)Auth|(?:Set|HTTP)?BasicAuth|PDO|mysqli(?:_connect)?|pg_connect|login|signIn|authenticate|NetworkCredential)\(([^()]*)\)`)

	exportedValue = regexp.MustCompile(`(?im)^[ \t]*(?:export[ \t]+)?\w*` + secretWord + `\w*=([^\s"'$(;][^\s;]*)`)

	saidValue = regexp.MustCompile("(?i)" + secretWord + "s?[\"'`]?\\s*(:|=|\\bis\\b|\\bwas\\b)\\s*[\"'`]?([^\\s\"'`,;:)][^\\s\"'`,;)]*)")

	keptSecrets = []*regexp.Regexp{
		regexp.MustCompile(`A(?:KIA|SIA|GPA|IDA|ROA|IPA|NPA|NVA)[0-9A-Z]{16}`),
		regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|glpat-[A-Za-z0-9_\-]{16,}|npm_[A-Za-z0-9]{20,}|dop_v1_[0-9a-f]{20,}`),
		regexp.MustCompile(`AIza[0-9A-Za-z_\-]{20,}`),
		regexp.MustCompile(`xox[abeoprs]-[0-9A-Za-z\-]{10,}`),
		regexp.MustCompile(`(?:sk|pk|rk|whsec)_(?:live_|test_)?[0-9A-Za-z]{16,}|sk-[A-Za-z0-9_\-]{16,}|SG\.[\w\-]{16,}\.[\w\-]{16,}|key-[0-9a-f]{20,}`),
		regexp.MustCompile(`eyJ[A-Za-z0-9_\-]{8,}\.[A-Za-z0-9_\-]{8,}\.[A-Za-z0-9_\-]*`),
		regexp.MustCompile(`base64:[A-Za-z0-9+/]{16,}={0,2}|\d{8,10}:[A-Za-z0-9_\-]{30,}`),
		regexp.MustCompile(`ssh-(?:rsa|ed25519|dss) [A-Za-z0-9+/=]{20,}`),
		regexp.MustCompile(`(?i)\b(?:bearer|basic) [A-Za-z0-9+/=._\-]{12,}`),
		regexp.MustCompile(`(?i)\b(?:[0-9a-f]{2}[:\-]){5}[0-9a-f]{2}\b`),
	}

	keyBlock = regexp.MustCompile(`(?s)-----BEGIN ([A-Z ]+)-----(.*?)(?:-----END [A-Z ]+-----|\z)`)

	longWord = regexp.MustCompile(`[A-Za-z0-9+/=_\-]{20,}`)

	recordID = regexp.MustCompile(`(?i)\b[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\b`)

	longNumber = regexp.MustCompile(`\b\d{8,}\b`)

	phoneNumber = regexp.MustCompile(`\+\d[\d ().\-]{7,}\d|\b0\d{1,3}[ \-]\d[\d \-]{5,}\d\b`)

	bankAccount = regexp.MustCompile(`\b[A-Z]{2}\d{2}(?: ?[A-Z0-9]{4}){2,7}(?: ?[A-Z0-9]{1,4})?\b`)

	webAddress = regexp.MustCompile("(?i)\\b([a-z][a-z0-9+.\\-]*)://([^\\s\"'`<>\\\\)(\\[\\]{}$%,;|][^\\s\"'`<>\\\\)\\]{}$%,;|]*)")

	gitAddress = regexp.MustCompile(`[\w.\-]+@[\w.\-]+\.[A-Za-z]{2,}:[\w.\-]+/[\w./\-]+`)

	emailAddress = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@(?:[A-Za-z0-9\-]+\.)+[A-Za-z]{2,}`)

	connectionPairs = regexp.MustCompile("(?i)(?:[\\w ]+=[^;\"'`\\s=][^;\"'`=]*;\\s*)+[\\w ]+=[^;\"'`\\s=][^;\"'`=]*")

	connectionValue = regexp.MustCompile("(?i)(host|hostname|server|data source|address|addr|port|dbname|database|initial catalog|user id|uid|user|username|password|pwd)\\s*=\\s*([^;\"'`]+)")

	hostName = regexp.MustCompile(`\b(?:[a-z0-9](?:[a-z0-9\-]*[a-z0-9])?\.)+(com|net|org|nl|be|de|fr|eu|uk|io|co|dev|app|cloud|local|internal|intranet|lan|test|ai|tech|info|biz|gov|edu)\b(?::\d+)?(?:/[\w./\-]*)?`)

	fourPartAddress = regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)

	sixPartAddress = regexp.MustCompile(`(?i)(?:[0-9a-f]{0,4}:){2,7}[0-9a-f]{0,4}`)

	absoluteFolder = regexp.MustCompile("(?:/(?:Users|home|root|var|srv|opt|mnt|private|etc|data|Volumes)/|~/|\\b[A-Za-z]:(?:\\\\\\\\|\\\\|/)(?:Users|home|inetpub|www|dev|projects)?)[^\\s\"'`<>{}$%,;|()]+")

	relativeFolder = regexp.MustCompile(`((?:[\w.\-]+/)+)[\w.\-]+\.(?:php|ts|tsx|js|vue|py|cs|go|json|md|ya?ml)\b`)
)

// sensitive is everything in one reading of a text that may not leave the project.
func (m *Masker) sensitive(text string, prose bool) []hidden {
	return slicesJoined(
		m.secrets(text, prose),
		m.connections(text),
		m.hosts(text, prose),
		m.folders(text, prose),
		m.numbers(text),
		m.properNames(text),
	)
}

func slicesJoined(lists ...[]hidden) []hidden {
	var all []hidden
	for _, list := range lists {
		all = append(all, list...)
	}

	return all
}

func (m *Masker) secrets(text string, prose bool) []hidden {
	var found []hidden
	keep := func(start, end int) {
		if value := strings.TrimSpace(text[start:end]); !isHarmless(value) {
			found = append(found, hidden{start, end, aSecret, m.secret(value)})
		}
	}

	for _, block := range keyBlock.FindAllStringSubmatchIndex(text, -1) {
		keep(block[4], block[5])
	}
	for _, opening := range []*regexp.Regexp{keyedValue, calledValue, defaultValue} {
		for _, at := range opening.FindAllStringSubmatchIndex(text, -1) {
			end := closing(text, at[3], text[at[2]])
			if isBinding(text, at[0], at[2]) || isInString(text, at[2]) && codeBehindAString.MatchString(text[at[3]:end]) {
				continue
			}
			keep(at[3], end)
		}
	}
	for _, call := range signInCall.FindAllStringSubmatchIndex(text, -1) {
		for at := call[2]; at < call[3]; at++ {
			if quote := text[at]; quote == '\'' || quote == '"' || quote == '`' {
				end := min(closing(text, at+1, quote), call[3])
				keep(at+1, end)
				at = end
			}
		}
	}
	for _, at := range exportedValue.FindAllStringSubmatchIndex(text, -1) {
		if digit.MatchString(text[at[2]:at[3]]) {
			keep(at[2], at[3])
		}
	}
	for _, at := range saidValue.FindAllStringSubmatchIndex(text, -1) {
		value, isSentence := text[at[4]:at[5]], isLetter(text[at[2]])
		if !prose && !isInComment(text, at[0]) || isPlainWord(value) || isSentence && describes.MatchString(value) {
			continue
		}
		keep(at[4], at[5])
	}
	for _, shape := range keptSecrets {
		for _, at := range shape.FindAllStringIndex(text, -1) {
			keep(at[0], at[1])
		}
	}
	for _, at := range longWord.FindAllStringIndex(text, -1) {
		if word := text[at[0]:at[1]]; isRandom(word) && !recordID.MatchString(word) {
			keep(at[0], at[1])
		}
	}

	return found
}

func (m *Masker) connections(text string) []hidden {
	var found []hidden
	for _, at := range webAddress.FindAllStringSubmatchIndex(text, -1) {
		rest := strings.TrimRight(text[at[4]:at[5]], ".:!?")
		at[5] = at[4] + len(rest)
		if rest == "" || isPublicAddress(rest) || strings.EqualFold(text[at[2]:at[3]], "php") {
			continue
		}
		signIn, address, signsIn := strings.Cut(rest, "@")
		if !signsIn {
			address = rest
		}
		host, path, hasPath := strings.Cut(address, "/")
		stands := m.host(host)
		if hasPath {
			stands += "/" + m.path(path)
		}
		kind := aHost
		if signsIn {
			stands, kind = m.person(signIn)+":"+m.secret(signIn)+"@"+stands, aConnection
		}
		found = append(found, hidden{at[4], at[5], kind, stands})
	}
	for _, at := range gitAddress.FindAllStringIndex(text, -1) {
		found = append(found, hidden{at[0], at[1], aHost, "git@" + m.host(text[at[0]:at[1]]) + ":path/path"})
	}
	for _, at := range emailAddress.FindAllStringIndex(text, -1) {
		if address := text[at[0]:at[1]]; !isPublicAddress(address[strings.Index(address, "@")+1:]) {
			found = append(found, hidden{at[0], at[1], anEmail, m.person(address) + "@example.com"})
		}
	}
	for _, list := range connectionPairs.FindAllStringIndex(text, -1) {
		for _, at := range connectionValue.FindAllStringSubmatchIndex(text[list[0]:list[1]], -1) {
			if value := text[list[0]+at[4] : list[0]+at[5]]; !isHarmless(value) {
				found = append(found, hidden{list[0] + at[4], list[0] + at[5], aConnection, m.secret(value)})
			}
		}
	}

	return found
}

func (m *Masker) hosts(text string, prose bool) []hidden {
	var found []hidden
	for _, at := range hostName.FindAllStringSubmatchIndex(text, -1) {
		name, ending := text[at[0]:at[1]], text[at[2]:at[3]]
		goesOn := at[1] < len(text) && (strings.ContainsRune("([-_", rune(text[at[1]])) || isKeyOfTheProgram.MatchString(text[:at[0]]) || text[at[1]] == '.' && at[1]+1 < len(text) && isLetter(text[at[1]+1]))
		isSure := strings.HasPrefix(name, "www.") || strings.Count(name[:at[3]-at[0]], ".") > 1 && (ending == "com" || ending == "nl" || ending == "eu")
		if isPublicAddress(name) || goesOn || !isSure && !prose && !isInText(text, at[0]) || isImportedPackage(text, at[0]) {
			continue
		}
		stands := m.host(name[:at[3]-at[0]])
		if strings.Contains(name, "/") {
			stands += "/" + m.path(name[strings.Index(name, "/")+1:])
		}
		found = append(found, hidden{at[0], at[1], aHost, stands})
	}
	for _, shape := range []*regexp.Regexp{fourPartAddress, sixPartAddress} {
		for _, at := range shape.FindAllStringIndex(text, -1) {
			number := spot{text, at[0], at[1]}
			address, err := netip.ParseAddr(text[at[0]:at[1]])
			if number.isInDrawing() || err != nil || address.IsLoopback() || address.IsUnspecified() || isStandInAddress(address) {
				continue
			}
			if address.Is6() && (!digit.MatchString(text[at[0]:at[1]]) || !prose && !isInText(text, at[0]) || number.touchesAWord()) {
				continue
			}
			found = append(found, hidden{at[0], at[1], anAddress, m.standIn(anAddress, address.String(), func(number string) string {
				if address.Is6() {
					return "2001:db8::" + number
				}

				return "192.0.2." + number
			})})
		}
	}

	return found
}

func (m *Masker) folders(text string, prose bool) []hidden {
	var found []hidden
	for _, at := range absoluteFolder.FindAllStringIndex(text, -1) {
		if value := text[at[0]:at[1]]; !strings.HasPrefix(value, "/folder") {
			found = append(found, hidden{at[0], at[1], aPath, m.standIn(aPath, value, func(number string) string { return "/folder" + number })})
		}
	}
	if !prose {
		return found
	}
	for _, at := range relativeFolder.FindAllStringSubmatchIndex(text, -1) {
		found = append(found, hidden{at[2], at[3], aPath, ""})
	}

	return found
}

func (m *Masker) numbers(text string) []hidden {
	var found []hidden
	records := recordID.FindAllStringIndex(text, -1)
	isInRecord := func(at []int) bool {
		return slices.ContainsFunc(records, func(record []int) bool { return at[0] < record[1] && record[0] < at[1] })
	}
	for _, at := range records {
		if value := text[at[0]:at[1]]; !strings.HasPrefix(value, "00000000-0000-4000-8000-") {
			found = append(found, hidden{at[0], at[1], aNumber, m.standIn(aNumber, value, func(number string) string {
				return "00000000-0000-4000-8000-" + strings.Repeat("0", 12-len(number)) + number
			})})
		}
	}
	for _, shape := range []*regexp.Regexp{longNumber, phoneNumber, bankAccount} {
		for _, at := range shape.FindAllStringIndex(text, -1) {
			value := text[at[0]:at[1]]
			if strings.HasSuffix(value, "000") || strings.HasPrefix(value, "1000") || strings.Trim(value, value[:1]) == "" || isInRecord(at) || isWrittenByPrograms(value) {
				continue
			}
			found = append(found, hidden{at[0], at[1], aNumber, m.standIn(aNumber, value, func(number string) string {
				return "1000" + strings.Repeat("0", max(0, 4-len(number))) + number
			})})
		}
	}

	return found
}

// isWrittenByPrograms says whether a number says nothing of anyone: a size such as 67108864, the largest number a type
// holds, or the digits in their order.
func isWrittenByPrograms(value string) bool {
	number, err := strconv.ParseUint(value, 10, 64)

	return err == nil && (number%1024 == 0 || number&(number+1) == 0) || strings.Contains("01234567890123456789", value)
}

// path is the neutral word for the way behind a host.
func (m *Masker) path(value string) string {
	if value == "" {
		return ""
	}

	return "path"
}

// closing is where the string that opened at a quote ends: the first quote of its kind no backslash stands before, or
// the end of the text.
func closing(text string, from int, quote byte) int {
	for at := from; at < len(text); at++ {
		switch text[at] {
		case '\\':
			at++
		case quote:
			return at
		}
	}

	return len(text)
}

var (
	harmless = regexp.MustCompile(`(?i)^(?:required|nullable|string|hashed|encrypted|confirmed|sometimes|current_password|bearer|basic|password|token|secret|min:\d+|max:\d+|[|, ])*$`)

	standsAlready = regexp.MustCompile(`(?i)^(?:(?:bearer|basic) )?(?:(?:secret|user|host)\d+(?:\.example)?)+$`)

	onlyFilledIn = regexp.MustCompile(`^[\s:/\-|.]*(?:(?:\$?\{[^}]*\}+|\$[\w>\-]+|%[sdv]|<[\w-]+>)[\s:/\-|.]*)+$`)

	letter = regexp.MustCompile(`[A-Za-z]`)
	digit  = regexp.MustCompile(`[0-9]`)

	// codeBehindAString is what follows a quote that closes a string rather than opens one.
	codeBehindAString = regexp.MustCompile(`^\s*[.,;)\]}+]`)

	// describes are the words a sentence says of a secret, such as sealed, given or valid.
	describes = regexp.MustCompile(`(?i)^[a-z]+(?:ed|en|ing|ly|able|id|nt)\.?$`)

	// isKeyOfTheProgram is a call whose text names something of the program itself: a route, a setting or a translation.
	isKeyOfTheProgram = regexp.MustCompile(`(?:__|\bt|trans|trans_choice|route|config|view|lang|setting)\(\s*["']$`)
)

func isHarmless(value string) bool {
	return harmless.MatchString(value) || standsAlready.MatchString(value) || onlyFilledIn.MatchString(value)
}

// plainWords are what a sentence says about a secret without giving it.
var plainWords = strings.Fields("a an the not never no required valid invalid empty null none nil missing set unset read sent given used passed optional stored always only checked typed already still now kept made true false string int bool wrong right hidden visible hashed encrypted changed reset new old here there its his her their my")

func isPlainWord(value string) bool {
	for _, word := range plainWords {
		if strings.EqualFold(strings.Trim(value, ".!?:"), word) {
			return true
		}
	}

	return strings.HasPrefix(value, "$") || strings.HasPrefix(value, "{")
}

// isRandom says whether a long word reads as made by a machine: letters and digits that keep taking turns.
func isRandom(word string) bool {
	for _, part := range strings.FieldsFunc(word, func(char rune) bool { return strings.ContainsRune("-_/=+", char) }) {
		turns := 3
		if strings.ToUpper(part) == part {
			turns = max(4, len(part)/4)
		}
		if len(part) >= 12 && turnsOf(part) >= turns {
			return true
		}
	}

	return len(word) >= 32 && turnsOf(word) >= 6 && strings.ToLower(word) != word && strings.ToUpper(word) != word
}

// turnsOf is how often a word goes from letters to digits or back.
func turnsOf(word string) int {
	turns := 0
	for at := 1; at < len(word); at++ {
		if isLetter(word[at-1]) && isDigit(word[at]) || isDigit(word[at-1]) && isLetter(word[at]) {
			turns++
		}
	}

	return turns
}

var publicAddresses = regexp.MustCompile(`(?i)^(?:(?:www\.)?w3\.org|json-schema\.org|localhost|127\.0\.0\.1|0\.0\.0\.0|(?:[\w.\-]+\.)?example(?:\.(?:com|org|net))?)(?:[:/?#]|$)`)

func isPublicAddress(address string) bool {
	if _, behind, signsIn := strings.Cut(address, "@"); signsIn {
		return standsAlready.MatchString(strings.Split(address, ":")[0]) && publicAddresses.MatchString(behind)
	}

	return publicAddresses.MatchString(address)
}

// isStandInAddress says whether an address is one that stands for no machine: those kept for examples and for groups.
func isStandInAddress(address netip.Addr) bool {
	return slices.ContainsFunc([]string{"192.0.2.0/24", "198.51.100.0/24", "203.0.113.0/24", "2001:db8::/32", "224.0.0.0/3"}, func(kept string) bool {
		return netip.MustParsePrefix(kept).Contains(address)
	})
}

// goImport is a line that only names a package, as Go's imports do.
var goImport = regexp.MustCompile(`^\s*(?:import\s+)?(?:[\w.]+\s+)?"[\w.\-]+\.[a-z]+/[\w./\-]+"\s*$`)

func isImportedPackage(text string, start int) bool {
	return goImport.MatchString(lineAt(text, start))
}

func lineAt(text string, at int) string {
	start := strings.LastIndex(text[:at], "\n") + 1
	if length := strings.Index(text[at:], "\n"); length >= 0 {
		return text[start : at+length]
	}

	return text[start:]
}

var commentSign = regexp.MustCompile(`(?:^|\s)(?://|#(?:[^\[]|$)|/?\*|<!--|"""|''')`)

// isBinding says whether a value is code a template binds, as in :secret="field.isSecret", rather than a text.
func isBinding(text string, key, quote int) bool {
	named := strings.TrimRightFunc(text[:key], func(char rune) bool {
		return char < 128 && (isLetter(byte(char)) || isDigit(byte(char)) || strings.ContainsRune("_-.", char))
	})
	isBound := strings.HasPrefix(text[len(named):], "v-") || named != "" && strings.ContainsRune(":@#", rune(named[len(named)-1]))

	return isBound && text[quote] == '"' && text[quote-1] == '='
}

func isInComment(text string, at int) bool {
	return commentSign.MatchString(text[strings.LastIndex(text[:at], "\n")+1 : at])
}

// isInText says whether a place in code is in a string or a comment, as far as its own line tells.
func isInText(text string, at int) bool {
	return isInString(text, at) || isInComment(text, at)
}

func isInString(text string, at int) bool {
	before := text[strings.LastIndex(text[:at], "\n")+1 : at]
	for _, quote := range []string{"'", `"`, "`"} {
		if strings.Count(before, quote)%2 == 1 {
			return true
		}
	}

	return false
}

// spot is a piece of a text, seen where it stands.
type spot struct {
	text       string
	start, end int
}

// beside are the signs right before and right after the piece, a line break where the text ends.
func (s spot) beside() (before, after byte) {
	before, after = '\n', '\n'
	if s.start > 0 {
		before = s.text[s.start-1]
	}
	if s.end < len(s.text) {
		after = s.text[s.end]
	}

	return before, after
}

// isInDrawing says whether four numbers with dots are a piece of an SVG path, which writes -3.3.7.7-3.3 and 2.7.4.5.6.
func (s spot) isInDrawing() bool {
	before, after := s.beside()
	goesOn := before == '.' || after == '.' && s.end+1 < len(s.text) && isDigit(s.text[s.end+1])

	return goesOn || before == '-' && (after == '-' || isLetter(after))
}

func (s spot) touchesAWord() bool {
	before, after := s.beside()

	return isLetter(before) || isDigit(before) || isLetter(after) || isDigit(after) || after == ':'
}

func isLetter(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}

func isDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

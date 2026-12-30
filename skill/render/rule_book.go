package render

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/rule"
	"github.com/jessegall/code-commandments/skill"
)

// RuleBook describes the rules of the languages asked for a page that shows findings: each rule by its name, and the
// title of each skill that teaches a repair.
type RuleBook struct {
	Skills map[string]string        `json:"skills"`
	Rules  map[string]DescribedRule `json:"rules"`
}

// DescribedRule is what a finding of one rule means, how it is repaired, when it is no sin, the skill that teaches the repair, and an
// example of code that breaks the rule and of code that keeps it.
type DescribedRule struct {
	Name    string `json:"name"`
	Meaning string `json:"meaning"`
	Repair  string `json:"repair"`
	Unless  string `json:"unless,omitempty"`
	Skill   string `json:"skill"`
	Wrong   string `json:"wrong,omitempty"`
	Right   string `json:"right,omitempty"`
}

func RuleBookOf(engines ...catalog.Engine) RuleBook {
	book := RuleBook{Skills: map[string]string{}, Rules: map[string]DescribedRule{}}
	for _, engine := range engines {
		for _, detector := range rule.Of(engine) {
			sin := detector.Sin().Definition()
			taught, known := skill.Slugged(sin.Slug())
			if !known {
				continue
			}
			lesson := taught.Definition()
			shown := exampleIn(lesson.Body, sin.Name)
			book.Skills[lesson.ID()] = subjectOf(lesson)
			book.Rules[sin.Name] = DescribedRule{
				Name:    capitalised(strings.ReplaceAll(sin.Name, "-", " ")),
				Meaning: sentence(sin.Description),
				Repair:  sentence(sin.Rule),
				Unless:  sin.Unless,
				Skill:   lesson.ID(),
				Wrong:   shown.wrong,
				Right:   shown.right,
			}
		}
	}

	return book
}

// example is the code a lesson shows for one rule, before its repair and after it: both, or none. The first of
// several repairs is the one shown.
type example struct {
	wrong, right string
}

var (
	lessonSection = regexp.MustCompile(`(?m)^#{1,3} (.*)$`)
	shownCode     = regexp.MustCompile("(?s)```\\w*\n(.*?)```")
	exampleHalf   = regexp.MustCompile(`(?m)^(?://|#) (Bad|Good).*$`)
)

// exampleIn is the example of the lesson's section on a rule; one section may teach several (`subject-ladder ·
// if-else-ladder`), and may say which language it is about (`compare-self — in PHP`).
func exampleIn(lesson, name string) example {
	sections := lessonSection.FindAllStringSubmatchIndex(lesson, -1)
	for at, section := range sections {
		taught, _, _ := strings.Cut(lesson[section[2]:section[3]], " — ")
		if !slices.Contains(strings.Split(taught, " · "), name) {
			continue
		}
		end := len(lesson)
		if at+1 < len(sections) {
			end = sections[at+1][0]
		}
		if code := shownCode.FindStringSubmatch(lesson[section[1]:end]); code != nil {
			return halvesOf(code[1])
		}
	}

	return example{}
}

func halvesOf(code string) example {
	var shown example
	marks := exampleHalf.FindAllStringSubmatchIndex(code, -1)
	for at, mark := range marks {
		end := len(code)
		if at+1 < len(marks) {
			end = marks[at+1][0]
		}
		half := strings.TrimRight(strings.TrimLeft(code[mark[1]:end], "\n"), "\n\t ")
		switch said := code[mark[2]:mark[3]]; {
		case said == "Bad" && shown.wrong == "":
			shown.wrong = half
		case said == "Good" && shown.right == "":
			shown.right = half
		}
	}
	if shown.wrong == "" || shown.right == "" {
		return example{}
	}

	return shown
}

// subjectOf is a skill's title as a short label: what stands before its dash when that names the skill, else the words
// of its slug.
func subjectOf(lesson skill.Definition) string {
	_, slug, _ := strings.Cut(lesson.Slug, "/")
	written, _, _ := strings.Cut(lesson.Title, " — ")
	if lettersOf(written) == lettersOf(slug) {
		return written
	}

	return capitalised(strings.ReplaceAll(slug, "-", " "))
}

func lettersOf(text string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsLetter(char) {
			return unicode.ToLower(char)
		}

		return -1
	}, text)
}

func sentence(text string) string {
	return strings.TrimSuffix(capitalised(text), ".") + "."
}

func capitalised(text string) string {
	first, size := utf8.DecodeRuneInString(text)

	return string(unicode.ToUpper(first)) + text[size:]
}

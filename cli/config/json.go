package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/jessegall/code-commandments/catalog"
	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/cli/source"
)

const SchemaFile = "config.schema.json"

// document is config.json as it is written: every key optional, in the order a reader meets them.
type document struct {
	Schema             string                               `json:"$schema,omitempty"`
	Paths              []string                             `json:"paths,omitempty"`
	Exclude            []string                             `json:"exclude,omitempty"`
	Base               string                               `json:"base,omitempty"`
	Disable            *disabled                            `json:"disable,omitempty"`
	Detectors          []string                             `json:"detectors,omitempty"`
	Packages           []string                             `json:"packages,omitempty"`
	Hooks              []string                             `json:"hooks,omitempty"`
	Agents             []string                             `json:"agents,omitempty"`
	Parallel           int                                  `json:"parallel,omitempty"`
	ReadAtOnce         int                                  `json:"read_at_once,omitempty"`
	CacheHours         float64                              `json:"cache_hours,omitempty"`
	CacheGigabytes     float64                              `json:"cache_gigabytes,omitempty"`
	PublicContracts    map[catalog.Engine][]string          `json:"public_contracts,omitempty"`
	ContractRegistrars map[catalog.Engine][]string          `json:"public_contract_registrars,omitempty"`
	ContractReasons    map[catalog.Engine]map[string]string `json:"public_contract_reasons,omitempty"`
	Configure          map[string][]map[string][]any        `json:"configure,omitempty"`
}

// disabled is what config.json turns off, by kind.
type disabled struct {
	Languages []string `json:"languages,omitempty"`
	Skills    []string `json:"skills,omitempty"`
	Sins      []string `json:"sins,omitempty"`
	Detectors []string `json:"detectors,omitempty"`
	Hooks     []string `json:"hooks,omitempty"`
	Agents    []string `json:"agents,omitempty"`
}

func ReadJSON(path string) (Config, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}

	return ParsedJSON(text)
}

func ParsedJSON(text []byte) (Config, error) {
	decoder := json.NewDecoder(bytes.NewReader(text))
	decoder.DisallowUnknownFields()
	decoder.UseNumber()

	var read document
	if err := decoder.Decode(&read); err != nil {
		return Config{}, &cli.InvalidConfiguration{Reason: "config.json: " + err.Error()}
	}

	return read.config()
}

func (d document) config() (Config, error) {
	config := Config{Paths: d.Paths, Excluded: d.Exclude, Base: d.Base, Detectors: d.Detectors, Packages: d.Packages, Hooks: d.Hooks, Agents: d.Agents, Parallel: d.Parallel, ReadAtOnce: d.ReadAtOnce, CacheHours: d.CacheHours, CacheGigabytes: d.CacheGigabytes, PublicContracts: d.PublicContracts}
	config.ContractRegistrars, config.ContractReasons = d.ContractRegistrars, d.ContractReasons

	if d.Disable != nil {
		languages, err := languagesNamed(d.Disable.Languages)
		if err != nil {
			return Config{}, err
		}

		config.DisabledLanguages = languages
		config.Disabled = append(config.Disabled, rulesNamed(Skill, d.Disable.Skills)...)
		config.Disabled = append(config.Disabled, rulesNamed(Sin, d.Disable.Sins)...)
		config.Disabled = append(config.Disabled, rulesNamed(Detector, d.Disable.Detectors)...)
		config.Disabled = append(config.Disabled, rulesNamed(Hook, d.Disable.Hooks)...)
		config.Disabled = append(config.Disabled, rulesNamed(Agent, d.Disable.Agents)...)
	}

	for _, target := range sortedKeys(d.Configure) {
		configurator, err := configuratorOf(target, d.Configure[target])
		if err != nil {
			return Config{}, err
		}

		config.Configurators = append(config.Configurators, configurator)
	}

	return config, nil
}

func rulesNamed(kind Kind, ids []string) []Rule {
	var rules []Rule

	for _, id := range ids {
		rules = append(rules, RuleNamed(kind, id))
	}

	return rules
}

func languagesNamed(names []string) ([]source.Language, error) {
	var languages []source.Language

	for _, name := range names {
		language, known := languageNamed(name)
		if !known {
			return nil, &cli.InvalidConfiguration{Reason: fmt.Sprintf("config.json: disable.languages names %q, which is not a language the tool reads.", name)}
		}

		languages = append(languages, language)
	}

	return languages, nil
}

func languageNamed(name string) (source.Language, bool) {
	for _, language := range source.Languages {
		if strings.EqualFold(LanguageName(language), name) {
			return language, true
		}
	}

	return "", false
}

func LanguageName(language source.Language) string {
	return strings.ToLower(language.LegacyCase())
}

func configuratorOf(target string, steps []map[string][]any) (Configurator, error) {
	configurator := Configurator{Target: RuleNamed(Detector, target)}

	for _, step := range steps {
		if len(step) != 1 {
			return Configurator{}, &cli.InvalidConfiguration{Reason: fmt.Sprintf("config.json: configure.%s holds a step naming %d methods; each step names one, as {\"layer\": [...]}.", target, len(step))}
		}

		for method, args := range step {
			call := Call{Method: method}

			for _, arg := range args {
				value, err := literal(arg)
				if err != nil {
					return Configurator{}, &cli.InvalidConfiguration{Reason: fmt.Sprintf("config.json: configure.%s.%s: %s", target, method, err)}
				}

				call.Args = append(call.Args, Arg{Value: value})
			}

			configurator.Calls = append(configurator.Calls, call)
		}
	}

	return configurator, nil
}

func literal(value any) (any, error) {
	switch typed := value.(type) {
	case json.Number:
		number, err := typed.Int64()
		if err != nil {
			return nil, fmt.Errorf("%s is not a whole number", typed)
		}

		return int(number), nil
	case []any:
		items := []any{}

		for _, item := range typed {
			each, err := literal(item)
			if err != nil {
				return nil, err
			}

			items = append(items, each)
		}

		return items, nil
	case map[string]any:
		return nil, fmt.Errorf("an argument is a string, a number, true, false, null or a list of those, never an object")
	default:
		return typed, nil
	}
}

func (c Config) JSON() []byte {
	written := document{Schema: "./" + SchemaFile, Paths: c.Paths, Exclude: c.Excluded, Base: c.Base, Detectors: c.Detectors, Packages: c.Packages, Hooks: c.Hooks, Agents: c.Agents, Parallel: c.Parallel, ReadAtOnce: c.ReadAtOnce, CacheHours: c.CacheHours, CacheGigabytes: c.CacheGigabytes, PublicContracts: c.PublicContracts}
	written.ContractRegistrars, written.ContractReasons = c.ContractRegistrars, c.ContractReasons

	if len(c.Disabled) > 0 || len(c.DisabledLanguages) > 0 {
		written.Disable = &disabled{}

		for _, language := range c.DisabledLanguages {
			written.Disable.Languages = append(written.Disable.Languages, LanguageName(language))
		}

		for _, rule := range c.Disabled {
			switch rule.Kind {
			case Skill:
				written.Disable.Skills = append(written.Disable.Skills, rule.ID())
			case Sin:
				written.Disable.Sins = append(written.Disable.Sins, rule.ID())
			case Hook:
				written.Disable.Hooks = append(written.Disable.Hooks, rule.ID())
			case Agent:
				written.Disable.Agents = append(written.Disable.Agents, rule.ID())
			default:
				written.Disable.Detectors = append(written.Disable.Detectors, rule.ID())
			}
		}
	}

	for _, configurator := range c.Configurators {
		if written.Configure == nil {
			written.Configure = map[string][]map[string][]any{}
		}

		target := configurator.Target.ID()

		for _, call := range configurator.Calls {
			args := []any{}
			for _, arg := range call.Args {
				args = append(args, arg.Value)
			}

			written.Configure[target] = append(written.Configure[target], map[string][]any{call.Method: args})
		}
	}

	var out bytes.Buffer

	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "    ")
	_ = encoder.Encode(written)

	return out.Bytes()
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}

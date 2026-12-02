package judge

import (
	"os"
	"runtime/pprof"

	"github.com/jessegall/code-commandments/cli"
	"github.com/jessegall/code-commandments/rule"
)

func profileOf(in *cli.Input) string {
	file, _ := in.Option("profile")

	return file
}

func profiled(file string, console cli.Console) (stop func()) {
	if file == "" {
		return func() {}
	}

	written, err := os.Create(file)
	if err != nil {
		console.Warn("no CPU profile is written: " + err.Error())

		return func() {}
	}

	if err := pprof.StartCPUProfile(written); err != nil {
		written.Close()
		console.Warn("no CPU profile is written: " + err.Error())

		return func() {}
	}

	return func() {
		pprof.StopCPUProfile()
		written.Close()
	}
}

func ruleProfileOf(in *cli.Input) string {
	file, _ := in.Option("rule-profile")

	return file
}

func rulesProfiled(file string, console cli.Console) (stop func()) {
	if file == "" {
		return func() {}
	}
	profile := rule.ProfileChecks()

	return func() {
		profile.Stop()
		written, err := os.Create(file)
		if err != nil {
			console.Warn("no rule profile is written: " + err.Error())

			return
		}
		defer written.Close()
		if _, err := profile.WriteTo(written); err != nil {
			console.Warn("no rule profile is written: " + err.Error())
		}
	}
}

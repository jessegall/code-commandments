package main

import (
	"bytes"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestEachProgressNumberReachesAPipeWholeAndOnALineOfItsOwn(t *testing.T) {
	c := newConsumer(t)
	whole := regexp.MustCompile("^\x1b\\]9;4;([013]);\\d+\x07\n$")

	for _, verb := range []string{"check", "judge"} {
		var said bytes.Buffer
		command := exec.Command(c.binary, verb, c.root, "--progress")
		command.Dir, command.Env, command.Stderr = c.root, c.env, &said
		if err := command.Run(); err != nil {
			t.Fatalf("%s: %v\n%s", verb, err, said.String())
		}

		states := ""
		for line := range strings.Lines(said.String()) {
			if !strings.Contains(line, "9;4;") {
				continue
			}
			number := whole.FindStringSubmatch(line)
			if number == nil {
				t.Errorf("%s: %q is not one whole number on a line of its own", verb, line)
				continue
			}
			states += number[1]
		}
		if !regexp.MustCompile("^31+0$").MatchString(states) {
			t.Errorf("%s: the numbers do not open, count and close the run: %q in %q", verb, states, said.String())
		}
	}
}

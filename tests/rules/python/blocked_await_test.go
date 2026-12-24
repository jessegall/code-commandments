package python_test

import (
	"testing"

	"github.com/jessegall/code-commandments/engine/python/pythontest"
)

func TestABlockingCallInACoroutineIsFoundAndAnAwaitIsNot(t *testing.T) {
	for name, test := range map[string]struct {
		source string
		want   int
	}{
		"sleeping on the loop":         {"import time\n\n\nasync def wait() -> None:\n    time.sleep(1)\n", 1},
		"a blocking request":           {"import requests\n\n\nasync def read(url: str) -> str:\n    return requests.get(url).text\n", 1},
		"a request by its own name":    {"from requests import get as read_page\n\n\nasync def read(url: str) -> str:\n    return read_page(url).text\n", 1},
		"a request imported inside":    {"async def read(url: str) -> str:\n    import requests\n\n    return requests.get(url).text\n", 1},
		"a function named the same":    {"def get(url: str) -> str:\n    return url\n\n\nasync def read(url: str) -> str:\n    return get(url)\n", 0},
		"a subprocess on the loop":     {"import subprocess\n\n\nasync def run(command: str) -> None:\n    subprocess.run(command, check=True)\n", 1},
		"the asynchronous counterpart": {"import asyncio\n\n\nasync def wait() -> None:\n    await asyncio.sleep(1)\n", 0},
		"handed to a thread":           {"import asyncio\nimport time\n\n\nasync def wait() -> None:\n    await asyncio.to_thread(lambda: time.sleep(1))\n", 0},
		"the same call in a plain def": {"import time\n\n\ndef wait() -> None:\n    time.sleep(1)\n", 0},
	} {
		t.Run(name, func(t *testing.T) {
			codebase := pythontest.FromSource(t, map[string]string{
				"app/waiting.py":   test.source,
				"requirements.txt": "requests==2.32.3\n",
			})
			found := shipped(t, "python-blocked-await").Find(codebase)

			if len(found) != test.want {
				t.Errorf("found %d, want %d: %v", len(found), test.want, found)
			}
		})
	}
}

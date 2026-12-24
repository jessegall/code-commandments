package judge

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestATestFolderOutsideThePathsIsReadForItsFakesButNeverJudged(t *testing.T) {
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, source := range map[string]string{
		"composer.json":                          `{"autoload": {"psr-4": {"App\\": "app/"}}, "autoload-dev": {"psr-4": {"Tests\\": "tests/"}}}`,
		".commandments/config.json":              `{"paths": ["app"]}`,
		"app/Engine/Contracts/Sleeper.php":       "<?php\n\nnamespace App\\Engine\\Contracts;\n\ninterface Sleeper\n{\n    public function sleep(int $seconds): void;\n}\n",
		"app/Engine/Contracts/SystemSleeper.php": "<?php\n\nnamespace App\\Engine\\Contracts;\n\nfinal class SystemSleeper implements Sleeper\n{\n    public function sleep(int $seconds): void\n    {\n        sleep($seconds);\n    }\n}\n",
		"app/Engine/Contracts/Clock.php":         "<?php\n\nnamespace App\\Engine\\Contracts;\n\ninterface Clock\n{\n    public function now(): int;\n}\n",
		"app/Engine/Contracts/SystemClock.php":   "<?php\n\nnamespace App\\Engine\\Contracts;\n\nfinal class SystemClock implements Clock\n{\n    public function now(): int\n    {\n        return time();\n    }\n}\n",
		"tests/Support/FakeSleeper.php":          "<?php\n\nnamespace Tests\\Support;\n\nuse App\\Engine\\Contracts\\Sleeper;\n\nfinal class FakeSleeper implements Sleeper\n{\n    public function sleep(int $seconds): void\n    {\n    }\n}\n",
		"tests/Feature/ClockTest.php":            "<?php\n\nnamespace Tests\\Feature;\n\nuse App\\Engine\\Contracts\\Clock;\n\nfinal class ClockTest\n{\n    public function test_the_clock_ticks(Clock $clock): void\n    {\n        assert($clock->now() > 0);\n    }\n}\n",
		"tests/Support/Contracts/Ticker.php":     "<?php\n\nnamespace Tests\\Support\\Contracts;\n\ninterface Ticker\n{\n    public function tick(): void;\n}\n",
		"tests/Support/Contracts/OneTicker.php":  "<?php\n\nnamespace Tests\\Support\\Contracts;\n\nfinal class OneTicker implements Ticker\n{\n    public function tick(): void\n    {\n    }\n}\n",
	} {
		path := filepath.Join(project, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	_, said, warned := judgedIn(t, project, "--sin=lone-implementer-interface", "--no-checklist")

	if !strings.Contains(said, "Contracts/Clock.php") {
		t.Errorf("an interface with one implementer anywhere is no longer found: %s%s", said, warned)
	}
	if strings.Contains(said, "Sleeper") {
		t.Errorf("an interface a test fake also implements is still a lone implementer: %s", said)
	}
	if strings.Contains(said, "tests/") {
		t.Errorf("a test folder outside the judged paths was judged: %s", said)
	}
}

func TestARoutesFolderOutsideThePathsIsReadForTheNamesItRegistersButNeverJudged(t *testing.T) {
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, source := range map[string]string{
		"composer.json":             `{"autoload": {"psr-4": {"App\\": "app/"}}, "require": {"laravel/framework": "^13.0"}}`,
		"composer.lock":             `{"packages": [{"name": "laravel/framework", "version": "v13.0.0", "replace": {"illuminate/support": "self.version"}}]}`,
		".commandments/config.json": `{"paths": ["app"]}`,
		"app/Pages/HomePage.php":    "<?php\n\nnamespace App\\Pages;\n\nfinal class HomePage\n{\n    public function address(): string\n    {\n        return route('orders.index');\n    }\n\n    public function run(): string\n    {\n        return route('actions.run');\n    }\n\n    public function gone(): string\n    {\n        return route('orders.gone');\n    }\n}\n",
		"app/Providers/Routes.php":  "<?php\n\nnamespace App\\Providers;\n\nuse Illuminate\\Support\\Facades\\Route;\n\nfinal class Routes\n{\n    public function register(): void\n    {\n        Route::get('/health', fn () => 'ok')->name('health');\n    }\n}\n",
		"routes/web.php":            "<?php\n\nuse Illuminate\\Support\\Facades\\Route;\n\nRoute::page('/orders', OrdersPage::class)->name('orders.index');\nRoute::post('/run', RunController::class)->middleware('auth')->name('actions.run');\nRoute::get('/old', fn () => redirect(route('routes.gone')));\n",
	} {
		path := filepath.Join(project, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	_, said, warned := judgedIn(t, project, "--sin=dangling-route-name", "--no-checklist")

	if !strings.Contains(said, "HomePage.php:19") {
		t.Errorf("a route no file registers is no longer found: %s%s", said, warned)
	}
	for _, line := range []string{"HomePage.php:9", "HomePage.php:14"} {
		if strings.Contains(said, line) {
			t.Errorf("a route registered in routes/web.php reads as registered nowhere: %s", said)
		}
	}
	if strings.Contains(said, "web.php") {
		t.Errorf("the routes folder outside the judged paths was judged: %s", said)
	}
}

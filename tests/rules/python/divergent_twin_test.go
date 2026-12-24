package python_test

import (
	"testing"

	"github.com/jessegall/code-commandments/engine/python/pythontest"
)

func TestATwinSharesFunctionsOfAModuleNotMethodsOfALibrarysObject(t *testing.T) {
	for name, test := range map[string]struct {
		source string
		want   int
	}{
		"functions of a module, one step forgotten": {`import os
import shutil


def export_stock(folder: str) -> None:
    os.makedirs(folder, exist_ok=True)
    shutil.copy2(f"{folder}/stock.csv", f"{folder}/stock.bak")
    os.chmod(f"{folder}/stock.tmp", 0o640)
    os.sync()
    os.replace(f"{folder}/stock.tmp", f"{folder}/stock.csv")


def export_prices(folder: str) -> None:
    os.makedirs(folder, exist_ok=True)
    shutil.copy2(f"{folder}/prices.csv", f"{folder}/prices.bak")
    os.chmod(f"{folder}/prices.tmp", 0o640)
    os.replace(f"{folder}/prices.tmp", f"{folder}/prices.csv")
`, 2},
		"one object of a library, used by two readers": {`import zipfile


def names_of(archive: zipfile.ZipFile) -> list[str]:
    archive.testzip()
    archive.printdir()
    archive.setpassword(b"stock")
    archive.extractall("stock")
    archive.close()

    return []


def prices_of(archive: zipfile.ZipFile) -> list[str]:
    archive.testzip()
    archive.printdir()
    archive.setpassword(b"prices")
    archive.extractall("prices")

    return []
`, 0},
	} {
		t.Run(name, func(t *testing.T) {
			codebase := pythontest.FromSource(t, map[string]string{"app/exports.py": test.source})
			if found := shipped(t, "divergent-twin").Find(codebase); len(found) != test.want {
				t.Errorf("found %d, want %d: %v", len(found), test.want, found)
			}
		})
	}
}

package contract

import (
	"slices"
	"testing"
)

func TestATwinOfAFileScannedAsARootIsScannedAsARoot(t *testing.T) {
	stream := &Stream{
		Header: Header{Roots: []string{"/shop/tests/Feature/CheckoutTest.php", "/shop/app"}},
		Files:  []*File{{Path: "/shop/tests/Feature/CheckoutTest.php"}, {Path: "/shop/app/Cart.php"}},
	}

	doubled := stream.TwiceOver()

	if !slices.Contains(doubled.Header.Roots, "/shop/tests/Feature/CheckoutTest.php.twin.php") {
		t.Errorf("the twin of a file scanned as a root is no root: %v", doubled.Header.Roots)
	}
	if slices.Contains(doubled.Header.Roots, "/shop/app/Cart.php.twin.php") {
		t.Errorf("the twin of a file under a folder root became a root of its own: %v", doubled.Header.Roots)
	}
	if len(stream.Header.Roots) != 2 {
		t.Errorf("doubling changed the original stream's roots: %v", stream.Header.Roots)
	}
}

func TestARootSpelledWithATrailingSlashStillNamesItsFile(t *testing.T) {
	stream := &Stream{
		Header: Header{Roots: []string{"/shop/tests/Feature/CheckoutTest.php/"}},
		Files:  []*File{{Path: "/shop/tests/Feature/CheckoutTest.php"}},
	}

	if roots := stream.TwiceOver().Header.Roots; !slices.Contains(roots, "/shop/tests/Feature/CheckoutTest.php.twin.php") {
		t.Errorf("a root spelled with a trailing slash gave its file's twin no root: %v", roots)
	}
}
